#!/usr/bin/env bash
# Test of programs_mode (lib.sh): which programs each part of the `programs-<lang>` job takes. Run: scripts/ci/programs-mode_test.sh
# lib.sh builds the harness when sourced, so the two functions are cut out of it and run against a fake harness that logs its arguments.
set -euo pipefail
lib=$(cd "$(dirname "$0")" && pwd)/lib.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/programs-mode.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
awk '/^programs_holdouts\(\) \{/,/^\}/ {print} /^programs_mode\(\) \{/,/^\}/ {print}' "$lib" > "$tmp/funcs.sh"
cd "$tmp"
log=$tmp/log
printf '#!/bin/sh\necho "$@" >> "%s"\n' "$log" > fake-harness
chmod +x fake-harness
HARNESS=$tmp/fake-harness
group() { :; }
check_clean() { :; }
. ./funcs.sh

mkdir -p programs/go/{docsearch,router,eventbus,truth,_x}
echo '{"programs":{"docsearch":{"role":"holdout"},"router":{},"eventbus":{}}}' > programs/go/_meta.json
fail=0
run() { # <part> -> the log of the harness calls ("rc=N" first)
  : > "$log"
  local rc=0
  programs_mode go "$@" > "$tmp/out" 2>&1 || rc=$?
  echo "rc=$rc"; cat "$log"
}
want() { # <name> <got> <want>
  if [ "$2" != "$3" ]; then echo "FAIL: $1"; echo "got:"; echo "$2"; echo "want:"; echo "$3"; fail=1; fi
}
gen='gen-programs -lang go'
take() { echo "take-truth -lang go -set programs -only $1 -twice=false"; }
grammar='check-grammar -lang go -set programs --no-todo'

want "holdout part takes that program only" "$(run docsearch)" "rc=0
$gen
$(take docsearch)"
want "a holdout part whose program does not exist passes and says so" "$(run memfs)" "rc=0"
grep -q 'does not exist yet' "$tmp/out" || { echo "FAIL: no message for a missing program"; fail=1; }
mkdir -p programs/go/memfs
echo '{"programs":{"docsearch":{"role":"holdout"},"memfs":{"role":"holdout"},"router":{},"eventbus":{}}}' > programs/go/_meta.json
want "a new holdout gets its own part" "$(run memfs)" "rc=0
$gen
$(take memfs)"
want "rest takes the others and the grammar" "$(run rest)" "rc=0
$gen
$(take eventbus)
$(take router)
$grammar"
want "no part takes everything" "$(run)" "rc=0
$gen
$(take docsearch)
$(take eventbus)
$(take memfs)
$(take router)
$grammar"
want "a program that is not a holdout is no part" "$(run router)" "rc=2"
want "a bad part name is refused" "$(run 'x;y')" "rc=2"
want "a name that does not exist passes" "$(run nothere)" "rc=0"
[ "$fail" = 0 ] && echo "programs-mode_test: ok"
exit "$fail"
