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
