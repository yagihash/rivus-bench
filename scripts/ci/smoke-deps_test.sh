#!/usr/bin/env bash
# Test of smoke_deps (lib.sh): what the scale smoke build prepares for a program's dependency. Run: scripts/ci/smoke-deps_test.sh
# lib.sh builds the harness when sourced, so the function is cut out of it and run with a fake dart and rustc that log their arguments.
set -euo pipefail
lib=$(cd "$(dirname "$0")" && pwd)/lib.sh
tmp=$(mktemp -d "${TMPDIR:-/tmp}/smoke-deps.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
awk '/^smoke_deps\(\) \{/,/^\}/' "$lib" > "$tmp/funcs.sh"
. "$tmp/funcs.sh"
log=$tmp/log
mkdir "$tmp/bin"
for tool in dart rustc; do
  printf '#!/bin/sh\necho "%s $* in ${PWD##*/} cache=${PUB_CACHE##*/}" >> "%s"\nexit "${FAKE_RC:-0}"\n' "$tool" "$log" > "$tmp/bin/$tool"
  chmod +x "$tmp/bin/$tool"
done
PATH=$tmp/bin:$PATH
unset PUB_CACHE
fail=0
# run <lang> <meta.json> [<directory>...]: smoke_deps and then a build, as _smoke_one chains them; prints the status and the tool calls.
run() {
  local lang=$1 meta=$2 d rc=0
  shift 2
  rm -rf "$tmp/prog"
  mkdir "$tmp/prog"
  echo "$meta" > "$tmp/prog/meta.json"
  for d in "$@"; do mkdir "$tmp/prog/$d"; done
  : > "$log"
  (cd "$tmp/prog" && smoke_deps "$lang" p "$tmp" && { [ "$lang" != rust ] || rustc main.rs; } && echo built >> "$log") || rc=$?
  echo "rc=$rc"
  sed "s|$tmp|T|g" "$log"
}
want() { # <name> <got> <want>
  if [ "$2" != "$3" ]; then echo "FAIL: $1"; echo "got:"; echo "$2"; echo "want:"; echo "$3"; fail=1; fi
}
path='{}'
cache='{"dependency":{"app":"app","dir":"pub-cache","kind":"pub-cache"}}'
crate='{"dependency":{"dir":"wraplib","kind":"crate"}}'

want "no dependency" "$(run dart '{}')" "rc=0
built"
want "a Dart path package" "$(run dart "$path" biglib)" "rc=0
dart pub get --offline in prog cache=
built"
want "a failing pub get of a path package fails" "$(FAKE_RC=3 run dart "$path" biglib)" "rc=3
dart pub get --offline in prog cache="
want "a Dart pub cache" "$(run dart "$cache" app pub-cache)" "rc=0
dart pub get --offline --enforce-lockfile in app cache=pub-cache
built"
want "a failing pub get of a pub cache fails" "$(FAKE_RC=3 run dart "$cache" app pub-cache)" "rc=3
dart pub get --offline --enforce-lockfile in app cache=pub-cache"
for c in "biglib {}" "wraplib $crate"; do
  dep=${c%% *}
  want "a Rust crate $dep" "$(run rust "${c#* }" "$dep")" "rc=0
rustc --edition=2024 --crate-type=rlib --crate-name=$dep --color=never -o T/libp.rlib $dep/src/lib.rs in prog cache=
rustc --extern $dep=T/libp.rlib main.rs in prog cache=
built"
done
want "Go needs nothing" "$(run go '{"dependency":{"dir":"wraplib","kind":"module"}}' wraplib)" "rc=0
built"

[ "$fail" = 0 ] && echo "smoke-deps_test: ok"
exit "$fail"
