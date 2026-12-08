# Sourced by the job scripts. `group <name>` starts a log group named after the step (it closes the previous one), so that a failure
# still shows which check failed. The group is closed when the script ends, also on a failure.
cd "$(dirname "${BASH_SOURCE[0]}")/../.."

_open=0
group() {
  if [ "$_open" = 1 ]; then echo "::endgroup::"; fi
  echo "::group::$1"
  _open=1
}
_close() {
  if [ "$_open" = 1 ]; then echo "::endgroup::"; fi
  _open=0
}
trap _close EXIT

# `check_clean <path>`: fails when the files under <path> differ from the commit (after `git add -N`, so new files count), and then
# prints the change as a patch in a block that can be applied: the truth of the rows that are for one machine only (the `arch` field,
# docs/DESIGN.md §2.6) can be taken only here, so a developer commits it from the log:
#   gh run view <run> --log-failed | scripts/ci/apply-patch-from-log.sh
check_clean() {
  git add -N "$1"
  if git diff --quiet -- "$1"; then
    return 0
  fi
  git diff --stat -- "$1" | tail -n 40
  echo "::error::$1 differs from the commit. The patch that makes it match is below (gzip, base64); apply it with scripts/ci/apply-patch-from-log.sh"
  echo "-----BEGIN PATCH-----"
  git diff --binary -- "$1" | gzip -9n | base64 | tr -d '\r'
  echo "-----END PATCH-----"
  return 1
}

# `latest_tag`: prints the newest `v*` tag of origin and fetches it (depth 1), so that `git archive <tag>` works in a shallow checkout.
# Prints nothing when there is no tag (a fork).
latest_tag() {
  local tag
  tag=$(git ls-remote --tags --refs origin 'v*' | sed 's|.*refs/tags/||' | sort -V | tail -1)
  if [ -z "$tag" ]; then
    return 0
  fi
  git fetch --quiet --depth=1 origin "refs/tags/$tag:refs/tags/$tag" >&2
  echo "$tag"
}

# `fetch_tags <tag>...`: fetches the given tags of origin (depth 1: the tests of harness/truthdiff read only their trees). Prints the ones
# that origin does not have (a fork) on stderr and returns 1 when any is missing.
fetch_tags() {
  local tag missing=0
  for tag in "$@"; do
    if git fetch --quiet --depth=1 origin "refs/tags/$tag:refs/tags/$tag" 2>/dev/null; then
      continue
    fi
    echo "tag $tag is not on origin" >&2
    missing=1
  done
  return "$missing"
}

# `combos_mode <lang>`: the `combos` mode of scripts/ci/<lang>.sh (the `combos-<lang>` job; docs/G13-PLAN.md §6.3). The generated combos
# files are compared with the commit, then the truth of the combos set is taken and compared. With no `combos/<lang>/fixtures` tree
# (no combination is committed yet) only reps.json is checked, so the mode passes trivially.
combos_mode() {
  local lang=$1
  group "Check the combos files ($lang)"
  go run ./harness/cmd/harness gen-combos -lang "$lang"
  check_clean "combos/$lang"
  if [ ! -d "combos/$lang/fixtures" ]; then
    echo "no combos/$lang/fixtures: nothing more to check"
    return 0
  fi
  if [ "$lang" = dart ]; then
    group "dart pub get"
    (cd grammar/dart && dart pub get)
  fi
  group "Check the combos truth ($lang)"
  if [ -n "${COMBOS_BATCH:-}" ]; then
    # The take starts one build per fixture at once; for Dart that is too many processes for a runner (it is killed). Take in batches.
    local ids failed=0
    ids=$(ls "combos/$lang/fixtures")
    while [ -n "$ids" ]; do
      local batch
      batch=$(echo "$ids" | head -n "$COMBOS_BATCH" | paste -sd, -)
      ids=$(echo "$ids" | tail -n +"$((COMBOS_BATCH + 1))")
      go run ./harness/cmd/harness take-truth -lang "$lang" -set combos -twice=false -only "$batch" || failed=1 # every batch runs, so that one run shows all the failures
    done
    [ "$failed" = 0 ]
  else
    go run ./harness/cmd/harness take-truth -lang "$lang" -set combos -twice=false
  fi
  check_clean "combos/$lang"
  group "Check the combos grammar ($lang)"
  go run ./harness/cmd/harness check-grammar -lang "$lang" -set combos
}

# `combos_ret_mode <lang>`: the return group of the combos job (docs/G14-PLAN.md, CI choice A): the generated files of
# combos/<lang>/return are compared with the commit, then their truth is taken and compared. Nothing to do while the language has
# no combos/<lang>/return/fixtures.
combos_ret_mode() {
  local lang=$1
  group "Check the return-direction combos files ($lang)"
  go run ./harness/cmd/harness gen-combos -lang "$lang" -dir ret
  check_clean "combos/$lang/return"
  if [ ! -d "combos/$lang/return/fixtures" ]; then
    echo "no combos/$lang/return/fixtures: nothing more to check"
    return 0
  fi
  group "Check the return-direction combos truth ($lang)"
  if [ -n "${COMBOS_BATCH:-}" ]; then # in batches, as combos_mode does (Dart)
    local ids failed=0
    ids=$(ls "combos/$lang/return/fixtures")
    while [ -n "$ids" ]; do
      local batch
      batch=$(echo "$ids" | head -n "$COMBOS_BATCH" | paste -sd, -)
      ids=$(echo "$ids" | tail -n +"$((COMBOS_BATCH + 1))")
      go run ./harness/cmd/harness take-truth -lang "$lang" -set combos-ret -twice=false -only "$batch" || failed=1
    done
    [ "$failed" = 0 ]
  else
    go run ./harness/cmd/harness take-truth -lang "$lang" -set combos-ret -twice=false
  fi
  check_clean "combos/$lang/return"
  group "Check the return-direction combos grammar ($lang)"
  go run ./harness/cmd/harness check-grammar -lang "$lang" -set combos-ret
}
