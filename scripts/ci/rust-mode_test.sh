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

# rust_shared_changed: the `shared` line of the index against the base's.
tmp=$(mktemp -d "${TMPDIR:-/tmp}/rust-mode.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
idx() { printf '{\n "fixtures": {\n  "a": "%s"\n },\n "schema": 2,\n "shared": "%s"\n}\n' "$2" "$1" > "$3"; }
idx aaaa 1111 "$tmp/base"
idx aaaa 2222 "$tmp/other-fixture"   # only a fixture hash differs
idx bbbb 1111 "$tmp/other-shared"
printf '{"fixtures":{},"schema":1}\n' > "$tmp/schema1"
shared() { # <want: changed|same> <base> <head>
  local got=same
  if rust_shared_changed "$2" "$3"; then got=changed; fi
  if [ "$got" != "$1" ]; then echo "FAIL: rust_shared_changed $2 $3: got $got, want $1"; fail=1; fi
}
shared same "$tmp/base" "$tmp/base"
shared same "$tmp/base" "$tmp/other-fixture"
shared changed "$tmp/base" "$tmp/other-shared"
shared changed "$tmp/schema1" "$tmp/base"
shared changed "$tmp/missing" "$tmp/base"

# rust_hand_edited: a truth file changed, and its fixture's hash did not.
idx aaaa 1111 "$tmp/base"
printf '{\n "fixtures": {\n  "a": "aaaa",\n  "b": "bbbb",\n  "c.d": "cccc"\n },\n "schema": 2,\n "shared": "1111"\n}\n' > "$tmp/h-base"
printf '{\n "fixtures": {\n  "a": "aaaa",\n  "b": "b2b2",\n  "c.d": "cccc",\n  "n": "nnnn"\n },\n "schema": 2,\n "shared": "1111"\n}\n' > "$tmp/h-head"
got=$(printf 'truth/rust/a.cfg.jsonl\ntruth/rust/a.calls.jsonl\ntruth/rust/b.cfg.jsonl\ntruth/rust/c.d.flow.jsonl\ntruth/rust/n.cfg.jsonl\ntruth/rust/_inputs.json\n' | rust_hand_edited "$tmp/h-base" "$tmp/h-head" | tr '\n' ' ')
if [ "$got" != "a c.d " ]; then echo "FAIL: rust_hand_edited: got '$got', want 'a c.d '"; fail=1; fi
[ "$fail" = 0 ] && echo "rust-mode_test: ok"
exit "$fail"
