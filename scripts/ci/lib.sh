# Sourced by the job scripts. `group <name>` starts a log group named after the step (it closes the previous one), so that a failure
# still shows which check failed. The group is closed when the script ends, also on a failure.
cd "$(dirname "${BASH_SOURCE[0]}")/../.."

# Build the harness once; the steps call this binary instead of `go run`, which links it again each time. RUNNER_TEMP is unset locally.
HARNESS="${RUNNER_TEMP:-${TMPDIR:-/tmp}}/harness"
go build -o "$HARNESS" ./harness/cmd/harness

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

# `combos_take <lang> <set> <ids>`: take the truth of a combos set (`combos` or `combos-ret`); <ids> is the fixture ids, one per line.
# With COMBOS_BATCH set the take runs in batches of that many ids: it starts one build per fixture at once, and for Dart that is too
# many processes for a runner (it is killed). Every batch runs, so that one run shows all the failures; the status fails if any failed.
combos_take() {
  local lang=$1 set=$2 ids=$3
  if [ -z "${COMBOS_BATCH:-}" ]; then
    "$HARNESS" take-truth -lang "$lang" -set "$set" -twice=false
    return
  fi
  local failed=0 batch
  while [ -n "$ids" ]; do
    batch=$(echo "$ids" | head -n "$COMBOS_BATCH" | paste -sd, -)
    ids=$(echo "$ids" | tail -n +"$((COMBOS_BATCH + 1))")
    "$HARNESS" take-truth -lang "$lang" -set "$set" -twice=false -only "$batch" || failed=1
  done
  [ "$failed" = 0 ]
}

# `combos_mode <lang>`: the `combos` mode of scripts/ci/<lang>.sh (the `combos-<lang>` job; docs/G13-PLAN.md §6.3). The generated combos
# files are compared with the commit, then the truth of the combos set is taken and compared. With no `combos/<lang>/fixtures` tree
# (no combination is committed yet) only reps.json is checked, so the mode passes trivially.
combos_mode() {
  local lang=$1
  group "Check the combos files ($lang)"
  "$HARNESS" gen-combos -lang "$lang"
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
  combos_take "$lang" combos "$(ls "combos/$lang/fixtures")"
  check_clean "combos/$lang"
  group "Check the combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set combos
}

# `combos_ret_mode <lang>`: the return group of the combos job (docs/G14-PLAN.md, CI choice A): the generated files of
# combos/<lang>/return are compared with the commit, then their truth is taken and compared. Nothing to do while the language has
# no combos/<lang>/return/fixtures.
combos_ret_mode() {
  local lang=$1
  group "Check the return-direction combos files ($lang)"
  "$HARNESS" gen-combos -lang "$lang" -dir ret
  check_clean "combos/$lang/return"
  if [ ! -d "combos/$lang/return/fixtures" ]; then
    echo "no combos/$lang/return/fixtures: nothing more to check"
    return 0
  fi
  group "Check the return-direction combos truth ($lang)"
  combos_take "$lang" combos-ret "$(ls "combos/$lang/return/fixtures")"
  check_clean "combos/$lang/return"
  group "Check the return-direction combos grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set combos-ret
}

# `programs_mode <lang>`: the programs group of the combos job (docs/G15-PLAN.md §4.1): the generated programs are compared with the
# commit, then their truth is taken and compared. Nothing to do while the language has no programs/<lang>. Go, Dart and Rust have a take.
programs_mode() {
  local lang=$1
  if [ ! -d "programs/$lang" ]; then
    echo "no programs/$lang: nothing to check"
    return 0
  fi
  group "Check the programs ($lang)"
  "$HARNESS" gen-programs -lang "$lang"
  check_clean "programs/$lang"
  group "Check the programs truth ($lang)"
  "$HARNESS" take-truth -lang "$lang" -set programs -twice=false
  check_clean "programs/$lang"
  group "Check the programs grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set programs
}

# `stdlib_mode <lang>`: the stdlib group of the combos job (G16): the generated stdlib/<lang> files are compared with the commit and the
# set is checked. Nothing to do while the language has no templates/<lang>/stdlib. The truth of the set is taken once `take-truth -set stdlib` exists.
stdlib_mode() {
  local lang=$1
  if [ ! -d "templates/$lang/stdlib" ]; then
    echo "no templates/$lang/stdlib: nothing to check"
    return 0
  fi
  group "Check the stdlib files ($lang)"
  "$HARNESS" gen-stdlib -lang "$lang"
  check_clean "stdlib/$lang"
  group "Check the stdlib grammar ($lang)"
  "$HARNESS" check-grammar -lang "$lang" -set stdlib
}
