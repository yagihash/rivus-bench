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
