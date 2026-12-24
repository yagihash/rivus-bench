#!/usr/bin/env bash
# Test of programs_mode (lib.sh): which programs each shard of the programs takes. Run: scripts/ci/programs-mode_test.sh
# lib.sh builds the harness when sourced, so the functions are cut out of it and run against a fake harness that logs its arguments.
set -euo pipefail
lib=$(cd "$(dirname "$0")" && pwd)/lib.sh
root=$(cd "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/programs-mode.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
for f in check_shard programs_shard programs_mode; do
  awk -v head="$f() {" '$0 == head, /^\}/' "$lib"
done > "$tmp/funcs.sh"
cd "$tmp"
log=$tmp/log
printf '#!/bin/sh\necho "$@" >> "%s"\n' "$log" > fake-harness
chmod +x fake-harness
HARNESS=$tmp/fake-harness
group() { :; }
check_clean() { :; }
dart() { :; }
. ./funcs.sh

fail=0
run() { # <lang> [<shard> <shards>] -> the log of the harness calls ("rc=N" first)
  : > "$log"
  local rc=0
  (programs_mode "$@") > "$tmp/out" 2>&1 || rc=$?
  echo "rc=$rc"; cat "$log"
}
want() { # <name> <got> <want>
  if [ "$2" != "$3" ]; then echo "FAIL: $1"; echo "got:"; echo "$2"; echo "want:"; echo "$3"; fail=1; fi
}
gen() { echo "gen-programs -lang $1"; }
take() { echo "take-truth -lang $1 -set programs -only $2 -twice=false"; }
grammar() { echo "check-grammar -lang $1 -set programs --no-todo"; }

mkdir -p programs/go/{big,mid,small,nopairs,truth,_x} programs/dart/{a,b,c} grammar/dart
echo '{"programs":{"big":{"pairs":3000},"mid":{"pairs":2000},"small":{"pairs":1000},"nopairs":{}}}' > programs/go/_meta.json
echo '{"programs":{"a":{"pairs":10},"b":{"pairs":10},"c":{"pairs":10}}}' > programs/dart/_meta.json

# big goes to shard 1, mid and small to shard 2; nopairs finds both at 3000 and goes to the lower one.
want "shard 1: largest first to the lightest shard, and the grammar" "$(run go 1 2)" "rc=0
$(gen go)
$(take go big)
$(take go nopairs)
$(grammar go)"
want "shard 2: no grammar" "$(run go 2 2)" "rc=0
$(gen go)
$(take go mid)
$(take go small)"
want "no argument takes everything" "$(run go)" "rc=0
$(gen go)
$(take go big)
$(take go mid)
$(take go small)
$(take go nopairs)
$(grammar go)"
want "equal pairs are spread by name" "$(run dart 2 2)" "rc=0
$(gen dart)
$(take dart b)"
want "a shard with no program passes" "$(run dart 4 4)" "rc=0
$(gen dart)"
want "a language with no programs passes" "$(run rust 1 2)" "rc=0"
want "a shard out of range is refused" "$(run go 3 2)" "rc=1"
want "a program name in place of a shard is refused" "$(run go rest)" "rc=2"

# Every program of the repository, and one without pairs, is taken by exactly one shard, for any number of shards; the grammar check runs once.
# once <lang> <programs dir> <shards to run> <shard count>: prints what is wrong, nothing when each program is taken once.
once() (
  lang=$1 dir=$2 list=$3 n=$4
  : > taken
  for s in $list; do
    got=$(run "$lang" "$s" "$n")
    [ "${got%%$'\n'*}" = "rc=0" ] || echo "$lang: shard $s of $n fails: $(cat "$tmp/out")"
    awk '$1 == "take-truth" {print $7} $1 == "check-grammar" {print "grammar"}' "$log" >> taken
  done
  for d in "$dir/$lang"/*/ grammar; do
    name=$(basename "$d")
    case "$name" in truth | _*) continue ;; esac
    c=$(grep -cx "$name" taken || true)
    [ "$c" = 1 ] || echo "$lang: '$name' is taken $c times by shards [$(echo $list)] of $n"
  done
)
for lang in go dart rust; do
  copy=$tmp/copy-$lang
  mkdir -p "$copy/programs/$lang" "$copy/grammar/dart"
  cp "$root/programs/$lang/_meta.json" "$copy/programs/$lang/"
  for d in "$root/programs/$lang"/*/ new-without-pairs; do mkdir "$copy/programs/$lang/$(basename "$d")"; done
  count=$(find "$copy/programs/$lang" -mindepth 1 -maxdepth 1 -type d | wc -l)
  cd "$copy"
  for n in $(seq 1 $((count + 1))); do
    d=$(once "$lang" programs "$(seq 1 "$n")" "$n")
    [ -z "$d" ] || { echo "FAIL: $n shards"; echo "$d"; fail=1; }
  done
  cd "$tmp"
done

# The calls of ci.yml: the steps that run `<lang>.sh programs` take every program exactly once between them.
# ci_diff <ci.yml> <lang>: prints what is wrong, nothing when the steps are right.
ci_diff() (
  ci=$1 lang=$2
  # The arguments of each run line that calls `<lang>.sh programs`: "- -" for none, else "<shard> <shards>".
  calls=$(awk -v cmd="run: ./scripts/ci/$lang.sh programs" '
    (i = index($0, cmd)) {args = substr($0, i + length(cmd)); sub(/^ /, "", args); print (args == "" ? "1 1" : args)}' "$ci")
  [ -n "$calls" ] || { echo "$lang: no step runs $lang.sh programs in $ci"; exit; }
  n=$(awk '{print $2}' <<<"$calls" | sort -u)
  if grep -qvE '^[1-9][0-9]* [1-9][0-9]*$' <<<"$calls" || [ "$(wc -l <<<"$n")" -ne 1 ]; then
    echo "$lang: the calls must be '<shard> <shards>' with one number of shards, got: $calls"; exit
  fi
  cd "$tmp/copy-$lang"
  once "$lang" programs "$(awk '{print $1}' <<<"$calls")" "$n"
)
for lang in go dart rust; do
  d=$(ci_diff "$root/.github/workflows/ci.yml" "$lang")
  [ -z "$d" ] || { echo "FAIL: the programs of $lang in ci.yml"; echo "$d"; fail=1; }
done
# Negative tests: steps that miss or repeat a shard are caught.
ci_with() { # <shards> <shard>... -> the diff of a ci.yml with one dart programs step per shard
  local n=$1 s
  shift
  for s in "$@"; do printf '        run: ./scripts/ci/dart.sh programs %s %s\n' "$s" "$n"; done > "$tmp/neg.yml"
  ci_diff "$tmp/neg.yml" dart
}
want "a missing shard is caught" "$(ci_with 3 1 2 | grep -c 'is taken 0 times' | awk '{print ($1 > 0)}')" "1"
want "a repeated shard is caught" "$(ci_with 2 1 2 2 | grep -c 'is taken 2 times' | awk '{print ($1 > 0)}')" "1"

[ "$fail" = 0 ] && echo "programs-mode_test: ok"
exit "$fail"
