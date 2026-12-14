#!/usr/bin/env bash
# Test of scripts/ci/pr-size.sh on a temporary git repository. Run: scripts/ci/pr-size_test.sh
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/pr-size.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/pr-size.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
git config user.email t@t; git config user.name t; git config commit.gpgsign false
mkdir -p harness truth fixtures docs
echo base > harness/a.go
git add -A; git commit -qm base
seq 300 > harness/code.go            # counts
seq 900 > harness/code_test.go       # tests: not counted
seq 900 > truth/x.jsonl              # generated: not counted
seq 900 > fixtures/f.go
seq 900 > docs/SPEC.md
git add -A; git commit -qm head
fail=0
out=$("$script" HEAD^1 HEAD)
case "$out" in *"300 lines"*"::warning::"*) ;; *) echo "FAIL: 300 code lines should warn, got: $out"; fail=1 ;; esac
out=$(LIMIT=300 "$script" HEAD^1 HEAD)
case "$out" in *"::warning::"*) echo "FAIL: exactly at the limit must not warn: $out"; fail=1 ;; esac
[ "$fail" = 0 ] && echo "pr-size_test: ok"
exit "$fail"
