#!/usr/bin/env bash
# Test of programs_mode (lib.sh): which programs each part of the `programs-<lang>` job takes. Run: scripts/ci/programs-mode_test.sh
# lib.sh builds the harness when sourced, so the two functions are cut out of it and run against a fake harness that logs its arguments.
set -euo pipefail
lib=$(cd "$(dirname "$0")" && pwd)/lib.sh
root=$(cd "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/programs-mode.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
awk '/^programs_own_part\(\) \{/,/^\}/ {print} /^programs_mode\(\) \{/,/^\}/ {print}' "$lib" > "$tmp/funcs.sh"
cd "$tmp"
log=$tmp/log
printf '#!/bin/sh\necho "$@" >> "%s"\n' "$log" > fake-harness
chmod +x fake-harness
HARNESS=$tmp/fake-harness
group() { :; }
check_clean() { :; }
. ./funcs.sh

# A program has 100 pairs unless it is named in the call.
meta() { # <lang> <name>=<pairs>...
  local lang=$1 kv; shift
  for kv in "$@"; do echo "{\"key\":\"${kv%=*}\",\"value\":{\"pairs\":${kv#*=}}}"; done |
    jq -s '{programs: from_entries}' > "programs/$lang/_meta.json"
}
mkdir -p programs/{go,dart}/{big,edge,router,truth,_x} grammar/dart
meta go big=1001 edge=1000 router=100
meta dart big=1001 edge=1000 router=100
dart() { :; }
fail=0
run() { # <lang> [<part>] -> the log of the harness calls ("rc=N" first)
  : > "$log"
  local rc=0
  programs_mode "$@" > "$tmp/out" 2>&1 || rc=$?
  echo "rc=$rc"; cat "$log"
}
want() { # <name> <got> <want>
  if [ "$2" != "$3" ]; then echo "FAIL: $1"; echo "got:"; echo "$2"; echo "want:"; echo "$3"; fail=1; fi
}
says() { grep -q "$1" "$tmp/out" || { echo "FAIL: no message '$1'"; fail=1; }; }
gen() { echo "gen-programs -lang $1"; }
take() { echo "take-truth -lang $1 -set programs -only $2 -twice=false"; }
grammar() { echo "check-grammar -lang $1 -set programs --no-todo"; }

want "a large program's part takes that program only" "$(run dart big)" "rc=0
$(gen dart)
$(take dart big)"
want "a part whose program does not exist passes" "$(run dart nothere)" "rc=0"
says 'does not exist yet'
want "a part whose program is not large passes" "$(run dart edge)" "rc=0"
says 'rest takes it'
want "rest takes the others and the grammar" "$(run dart rest)" "rc=0
$(gen dart)
$(take dart edge)
$(take dart router)
$(grammar dart)"
all="rc=0
$(gen go)
$(take go big)
$(take go edge)
$(take go router)
$(grammar go)"
want "Go has one part: rest takes large programs too" "$(run go rest)" "$all"
want "no part takes everything" "$(run go)" "$all"
want "a bad part name is refused" "$(run go 'x;y')" "rc=2"

# The parts of the `programs-<lang>` job in ci.yml against programs/<lang>: every program is taken by exactly one part, and every large Dart or Rust
# program has its own. A part whose program does not exist yet is allowed until the coming programs are all in Rust.
# parts_of <ci.yml> <lang>: the part list of the job, one per line.
parts_of() {
  awk -v job="  programs-$2:" '$0 == job {on=1; next} on && /^  [a-z]/ {on=0} on && /part: \[/ {s=$0; sub(/.*part: \[/, "", s); sub(/\].*/, "", s); gsub(/ /, "", s); gsub(/,/, "\n", s); print s}' "$1"
}
# parts_diff <ci.yml> <programs dir> <lang>: runs programs_mode for each part on a copy of the program names and _meta.json, and prints what is
# wrong, nothing when the parts are right.
parts_diff() (
  ci=$1 dir=$2 lang=$3
  parts=$(parts_of "$ci" "$lang")
  [ -n "$parts" ] || { echo "$lang: no part list found for job programs-$lang in $ci"; exit; }
  copy=$(mktemp -d "$tmp/copy.XXXXXX")
  mkdir -p "$copy/programs/$lang" "$copy/grammar/dart"
  cp "$dir/$lang/_meta.json" "$copy/programs/$lang/"
  for d in "$dir/$lang"/*/; do mkdir "$copy/programs/$lang/$(basename "$d")"; done
  cd "$copy"
  : > taken
  for p in $parts; do
    got=$(run "$lang" "$p")
    [ "${got%%$'\n'*}" = "rc=0" ] || echo "$lang: part '$p' fails: $(cat "$tmp/out")"
    awk -v part="$p" '$1 == "take-truth" {print $7, part}' "$log" >> taken
  done
  for d in programs/"$lang"/*/; do
    name=$(basename "$d")
    case "$name" in truth | _*) continue ;; esac
    n=$(awk -v name="$name" '$1 == name' taken | wc -l | tr -d ' ')
    [ "$n" = 1 ] || echo "$lang: program '$name' is taken by $n parts, not 1"
  done
  [ "$lang" = go ] && exit
  for name in $(jq -r '.programs // {} | to_entries[] | select(.value.pairs > 1000) | .key' "programs/$lang/_meta.json"); do
    grep -qx "$name" <<<"$parts" || echo "$lang: large program '$name' has no part of its own in programs-$lang"
  done
)
for lang in go dart rust; do
  d=$(parts_diff "$root/.github/workflows/ci.yml" "$root/programs" "$lang")
  [ -z "$d" ] || { echo "FAIL: parts of programs-$lang"; echo "$d"; fail=1; }
done
# Negative tests on a temp copy: each hole is caught.
neg=$tmp/neg
mkdir -p "$neg/programs"
cp -R "$root/programs/dart" "$neg/programs/dart"
dart_parts() { # <list> -> a ci.yml whose programs-dart job has these parts
  printf '  programs-dart:\n        part: [%s]\n' "$1" > "$neg/ci.yml"
  parts_diff "$neg/ci.yml" "$neg/programs" dart
}
want "a large program with no part is caught" "$(dart_parts 'docsearch, sheet, rest')" "dart: program 'memfs' is taken by 0 parts, not 1
dart: large program 'memfs' has no part of its own in programs-dart"
want "a missing rest is caught" "$(dart_parts 'docsearch, memfs, sheet' | grep -c "program 'router' is taken by 0 parts")" "1"
want "a repeated part is caught" "$(dart_parts 'docsearch, docsearch, memfs, sheet, rest')" "dart: program 'docsearch' is taken by 2 parts, not 1"

[ "$fail" = 0 ] && echo "programs-mode_test: ok"
exit "$fail"
