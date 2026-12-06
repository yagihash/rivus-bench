#!/usr/bin/env bash
# Test of rust_take_mode (rust-mode.sh). Run: scripts/ci/rust-mode_test.sh
set -euo pipefail
. "$(dirname "$0")/rust-mode.sh"
fail=0
check() { # <event name or "-" for unset> <want>
  local got
  if [ "$1" = - ]; then got=$(env -u GITHUB_EVENT_NAME bash -c '. "$0"; rust_take_mode' "$(dirname "$0")/rust-mode.sh")
  else got=$(GITHUB_EVENT_NAME=$1 rust_take_mode); fi
  if [ "$got" != "$2" ]; then echo "FAIL: GITHUB_EVENT_NAME=$1: got $got, want $2"; fail=1; fi
}
check pull_request pr
check pull_request_target full
check push full
check workflow_dispatch full
check schedule full
check '' full
check - full
[ "$fail" = 0 ] && echo "rust-mode_test: ok"
exit "$fail"
