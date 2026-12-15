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
idx() { printf '{"schema":3,"shared":"%s"}\n' "$1" > "$2"; }
idx 1111 "$tmp/base"
idx 2222 "$tmp/other-shared"
printf '{"fixtures":{},"schema":1}\n' > "$tmp/schema1"
printf '{\n "fixtures": {\n  "a": "aaaa"\n },\n "schema": 2,\n "shared": "1111"\n}\n' > "$tmp/schema2"
shared() { # <want: changed|same> <base> <head>
  local got=same
  if rust_shared_changed "$2" "$3"; then got=changed; fi
  if [ "$got" != "$1" ]; then echo "FAIL: rust_shared_changed $2 $3: got $got, want $1"; fail=1; fi
}
shared same "$tmp/base" "$tmp/base"
shared same "$tmp/schema2" "$tmp/base"
shared changed "$tmp/base" "$tmp/other-shared"
shared changed "$tmp/schema1" "$tmp/base"
shared changed "$tmp/missing" "$tmp/base"

# rust_arch_take_flags: all arch rows when the shared hash moved, only those whose hash moved otherwise.
flags() { # <shared changed> <want>
  local got
  got=$(rust_arch_take_flags "$1")
  if [ "$got" != "$2" ]; then echo "FAIL: rust_arch_take_flags $1: got '$got', want '$2'"; fail=1; fi
}
flags 1 ''
flags 0 '-skip-unchanged'

# rust_inputs_shrunk: the index lost fixture entries (the `shared` line is not an entry).
printf '{\n "fixtures": {\n  "a": "aaaa",\n  "b": "bbbb"\n },\n "schema": 3,\n "shared": "1111"\n}\n' > "$tmp/full-idx"
printf '{\n "fixtures": {\n  "a": "aaaa"\n },\n "schema": 3,\n "shared": "1111"\n}\n' > "$tmp/arch-idx"
shrunk() { # <want: shrunk|kept> <before> <after>
  local got=kept
  if rust_inputs_shrunk "$2" "$3"; then got=shrunk; fi
  if [ "$got" != "$1" ]; then echo "FAIL: rust_inputs_shrunk $2 $3: got $got, want $1"; fail=1; fi
}
shrunk shrunk "$tmp/full-idx" "$tmp/arch-idx"
shrunk kept "$tmp/full-idx" "$tmp/full-idx"
shrunk kept "$tmp/arch-idx" "$tmp/full-idx"

# rust_hand_edited: a truth file changed, and its fixture's hash file did not (a git repository: the refs are commits).
repo="$tmp/repo"
mkdir -p "$repo/truth/rust"
(
  cd "$repo"
  git init -q
  git config user.email t@t; git config user.name t; git config commit.gpgsign false
  for i in a:aaaa b:bbbb c.d:cccc; do printf '%s\n' "${i#*:}" > "truth/rust/${i%%:*}.inputs"; done
  git add -A; git commit -qm base
  printf 'b2b2\n' > truth/rust/b.inputs
  printf 'nnnn\n' > truth/rust/n.inputs
  git add -A; git commit -qm head
  # z has no hash file in base or head: nothing to compare, so it is not listed
  got=$(printf 'truth/rust/a.cfg.jsonl\ntruth/rust/a.calls.jsonl\ntruth/rust/b.cfg.jsonl\ntruth/rust/c.d.flow.jsonl\ntruth/rust/n.cfg.jsonl\ntruth/rust/z.cfg.jsonl\ntruth/rust/_inputs.json\ntruth/rust/b.inputs\n' | rust_hand_edited HEAD^1 HEAD | tr '\n' ' ')
  if [ "$got" != "a c.d " ]; then echo "FAIL: rust_hand_edited: got '$got', want 'a c.d '"; exit 1; fi
) || fail=1
[ "$fail" = 0 ] && echo "rust-mode_test: ok"
exit "$fail"
