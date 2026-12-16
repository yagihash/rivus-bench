#!/usr/bin/env bash
# Test of programs_mode (lib.sh): which programs each part of the `programs-<lang>` job takes. Run: scripts/ci/programs-mode_test.sh
# lib.sh builds the harness when sourced, so the two functions are cut out of it and run against a fake harness that logs its arguments.
set -euo pipefail
lib=$(cd "$(dirname "$0")" && pwd)/lib.sh
root=$(cd "$(dirname "$0")/../.." && pwd)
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
# The parts of the `programs-<lang>` job in ci.yml against the holdouts of programs/<lang>/_meta.json: the parts must be the holdouts plus `rest`,
# and each part but rest must be a program that exists. A holdout with no part is never taken in CI; a part with no program takes nothing.
# parts_diff <ci.yml> <programs dir> <lang>: prints the difference, nothing when the parts are right.
parts_diff() {
  local ci=$1 dir=$2 lang=$3 parts holds p
  parts=$(awk -v job="  programs-$lang:" '$0 == job {on=1; next} on && /^  [a-z]/ {on=0} on && /part: \[/ {s=$0; sub(/.*part: \[/, "", s); sub(/\].*/, "", s); gsub(/ /, "", s); gsub(/,/, "\n", s); print s}' "$ci" | sort)
  [ -n "$parts" ] || { echo "$lang: no part list found for job programs-$lang in $ci"; return; }
  holds=$({ jq -r '.programs // {} | to_entries[] | select(.value.role == "holdout") | .key' "$dir/$lang/_meta.json"; echo rest; } | sort)
  if [ "$parts" != "$holds" ]; then
    echo "$lang: the parts of programs-$lang differ from the holdouts of programs/$lang/_meta.json plus rest"
    comm -13 <(echo "$parts") <(echo "$holds") | sed 's/^/  holdout with no part: /'
    comm -23 <(echo "$parts") <(echo "$holds") | sed 's/^/  part that is no holdout: /'
  fi
  for p in $parts; do
    [ "$p" = rest ] || [ -d "$dir/$lang/$p" ] || echo "$lang: part '$p' of programs-$lang has no program programs/$lang/$p"
  done
}
for lang in go dart rust; do
  d=$(parts_diff "$root/.github/workflows/ci.yml" "$root/programs" "$lang")
  [ -z "$d" ] || { echo "FAIL: parts of programs-$lang"; echo "$d"; fail=1; }
done
# Negative tests on a temp copy: both holes are caught.
neg=$tmp/neg
mkdir -p "$neg/programs"
cp -R "$root/programs/go" "$neg/programs/go"
cp "$root/.github/workflows/ci.yml" "$neg/ci.yml"
want "the real parts of go are right" "$(parts_diff "$neg/ci.yml" "$neg/programs" go)" ""
sed '/^  programs-go:/,/^  axes-go:/ s/part: \[docsearch, memfs, rest\]/part: [docsearch, rest]/' "$neg/ci.yml" > "$neg/ci-missing.yml"
want "a holdout with no part is caught" "$(parts_diff "$neg/ci-missing.yml" "$neg/programs" go | grep -c 'holdout with no part: memfs')" "1"
sed '/^  programs-go:/,/^  axes-go:/ s/part: \[docsearch, memfs, rest\]/part: [docsearch, memfs, ghost, rest]/' "$neg/ci.yml" > "$neg/ci-extra.yml"
want "a part with no program is caught" "$(parts_diff "$neg/ci-extra.yml" "$neg/programs" go | grep -c "part 'ghost'.*has no program")" "1"
want "a part that is no holdout is caught" "$(parts_diff "$neg/ci-extra.yml" "$neg/programs" go | grep -c 'part that is no holdout: ghost')" "1"

[ "$fail" = 0 ] && echo "programs-mode_test: ok"
exit "$fail"
