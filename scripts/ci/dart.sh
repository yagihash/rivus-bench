#!/usr/bin/env bash
# The commands of the Dart steps of .github/workflows/ci.yml (Stage 3: the Dart grammar, fixtures and truth). The lister rewrites
# grammar/dart/kinds.txt (and pub get may touch pubspec.lock), and the step fails when that differs from what is committed, so kinds.txt
# cannot be edited by hand or left stale after a bump. The same goes for the fixtures and the truth.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# The takes compile a wrapped copy of each fixture, so a compile error of a file as committed does not show there (#1016). This compiles
# the Dart files of the five trees as they are: a temporary copy of them and of the runtime, one package config, and one entry file that
# imports every library of the copy (a `part` is compiled with its library), so that one compile covers them all and names each file with
# an error. The one edit of the copy: every combos xmod fixture has its own package `xmod_lib`, which one package config cannot hold, so
# its import becomes the relative path to the same file. `dart.sh compile` runs this alone.
check_dart_compiles() (
  tmp=$(mktemp -d "${TMPDIR:-/tmp}/dart-compile.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  trees=(fixtures axes combos stdlib codegen)
  dep=harness/rt/dart-pubcache/hosted/example.invalid/rb_hostdep-1.0.0
  git ls-files -z -co --exclude-standard -- "${trees[@]/%//dart/*.dart}" harness/rt/dart/lib "$dep/lib" |
    tar -cf - --null -T - | tar -xf - -C "$tmp"
  find "$tmp/combos/dart/xmod" -path '*/app/*.dart' -exec perl -pi -e "s{'package:xmod_lib/}{'../lib/lib/}" {} +
  lang=$(sed -n 's/^  sdk: \^\([0-9]*\.[0-9]*\).*/\1/p' harness/rt/dart/pubspec.yaml)
  mkdir "$tmp/.dart_tool"
  cat >"$tmp/.dart_tool/package_config.json" <<JSON
{"configVersion":2,"packages":[
{"name":"rivus_bench_rt","rootUri":"../harness/rt/dart","packageUri":"lib/","languageVersion":"$lang"},
{"name":"rb_hostdep","rootUri":"../$dep","packageUri":"lib/","languageVersion":"$lang"},
{"name":"committed","rootUri":"../","languageVersion":"$lang"}]}
JSON
  cd "$tmp"
  { find "${trees[@]/%//dart}" -name '*.dart' -print0 | xargs -0 grep -L '^part of ' || true; } | sort |
    awk '{ printf "import \047%s\047 as m%d;\n", $0, NR }' >entry.dart
  grep -q '^import' entry.dart # fails when nothing was found
  echo "compiling $(grep -c '^import' entry.dart) libraries"
  echo 'void main() {}' >>entry.dart
  dart compile kernel -o entry.dill entry.dart
)

# `dart.sh xmod` is the `axes-xmod-dart` xmod step (G17: a callee in another module), which is in the `dart` job; `dart.sh combos` is the
# `combos-dart` step; `dart.sh <shard> <shards>` is a shard of the `dart` step (the default is `1 1`: that whole step, which is what no
# argument runs, as CI does); `dart.sh scale` is the `dart` scale step, which the `dart` step does not run.
if [ "${1:-}" = compile ]; then # that compile alone; in CI it is part of the `static` part of the `dart` step
  group "Compile the committed Dart fixtures"
  check_dart_compiles
  exit 0
fi
if [ "${1:-}" = async ]; then # the `combos-async-dart` step (G18: the body runs in an async or concurrent callee)
  COMBOS_BATCH=20 async_mode dart "${2:-1}" "${3:-1}" # `async <shard> <shards>`
  exit 0
fi
if [ "${1:-}" = dyn ]; then # the `combos-dyn-dart` step (G22: the callee is reached by a `dynamic` call or Function.apply)
  COMBOS_BATCH=20 dyn_mode dart "${2:-1}" "${3:-1}" # `dyn <shard> <shards>`
  exit 0
fi
if [ "${1:-}" = nest ]; then # the `small-dart` nest step (G23: a context inside a context)
  COMBOS_BATCH=20 nest_mode dart
  exit 0
fi
if [ "${1:-}" = try ]; then # the `small-dart` try step (TRY-a: the body sits inside exception handling)
  COMBOS_BATCH=20 try_mode dart
  exit 0
fi
if [ "${1:-}" = xmod ]; then
  COMBOS_BATCH=20 xmod_mode dart
  exit 0
fi
if [ "${1:-}" = programs ]; then # the `programs-dart` step (G15, G19: the programs and their truth)
  # `programs <shard> <shards>`: CI runs the shards in separate jobs (see programs_shard). No argument runs all.
  programs_mode dart "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = axes ]; then # the `axes-xmod-dart` axes step (G24: the pairs of a flow and its control, by axis)
  axes_mode dart
  exit 0
fi
if [ "${1:-}" = codegen ]; then # the `small-dart` codegen step (G29: generated code and macros)
  codegen_mode dart
  exit 0
fi
if [ "${1:-}" = stdlib ]; then # the `small-dart` stdlib step (G16, G20: the std functions; shard N of M takes every Mth kind)
  stdlib_mode dart "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = combos ]; then
  COMBOS_BATCH=20 combos_mode dart
  COMBOS_BATCH=20 combos_ret_mode dart # the return direction (CI choice A)
  exit 0
fi
if [ "${1:-}" = scale ]; then # the `dart` scale step: what grows with every scale shape, apart from the rest of the Dart checks (the job time)
  # The harness/scale tests that need dart, picked by name: a new one gets in only with `Dart` in the name of its top-level test
  # (func TestDart...). -v so that the log shows each one ran and none skipped.
  group "Test the Dart scale renderers"
  go test -v ./harness/scale -run Dart

  # The scale programs: the committed perf/dart/ must be what the generator makes, and a build and run of each
  # must give the truth it claims.
  group "Check the Dart scale programs"
  "$HARNESS" gen-scale -committed -lang dart
  git add -N perf/dart/
  git diff --exit-code perf/dart/

  group "Check the Dart scale truth by running"
  "$HARNESS" check-scale -lang dart

  dart_smoke_build() { dart compile kernel -o "$2/$1.dill" bench.dart; }
  scale_smoke dart dart_smoke_build
  exit 0
fi

# The `dart` step, which can be split (`dart.sh <shard> <shards>`; CI runs it whole). The parts below are listed in order and part N goes to
# shard N mod <shards>: with 2 shards, shard 1 runs the static checks (with the tests of darttake) and the truth take, shard 2 runs the other
# tests. Every shard runs pub get and the kinds check (the first steps). shard_packages_check fails when the shards together do not
# list each part exactly once.
dart_parts="static
tests
truth"
shard=${1:-1}
shards=${2:-1}
check_shard "$shard" "$shards"
shard_packages_check "$dart_parts" "$shards"
mine=" $(shard_packages "$dart_parts" "$shard" "$shards" | tr '\n' ' ')"
if [ "$mine" = " " ]; then
  echo "error: no part to run in shard $shard of $shards" >&2
  exit 1
fi
run_part() { case "$mine" in *" $1 "*) return 0 ;; *) return 1 ;; esac; }

group "dart pub get"
(cd grammar/dart && dart pub get)

group "Check that _meta.json agrees with the pins"
./scripts/ci/check-meta-pins.sh dart

group "List the Dart kinds"
(cd grammar/dart && dart run bin/list_kinds.dart > kinds.txt)

group "Check that grammar/dart is up to date"
git diff --exit-code grammar/dart/

if run_part tests; then
  # The Dart runtime tests skip without dart, so they run here (the go job has no Dart).
  # The harness/truth tests that need dart also skip in the go job. TestTakeDartMatchesCommitted is skipped: it only repeats "Check the Dart truth" below.
  group "Test the Dart runtime and truth"
  go test ./harness/rt/dart
  go test ./harness/truth -run Dart -skip TestTakeDartMatchesCommitted

  # The tests of the program take that need dart, picked by name as above. -v for the same reason. They generate and take their own
  # testdata programs and no program of programs/dart, so no holdout. Those of darttake, the slow ones, are in the `static` part.
  group "Test the Dart program take"
  go test -v ./harness/programs -run Dart
fi

if run_part static; then
  group "Check the Dart table"
  "$HARNESS" check-grammar -lang dart --no-todo

  # Rows marked `experimental <flag>` are n/a because the syntax is behind that experiment: fail when it ships.
  group "Check that the experiments are still experiments"
  "$HARNESS" check-experiments -lang dart

  group "Check the Dart fixtures"
  "$HARNESS" generate -lang dart
  git add -N fixtures/dart
  git diff --exit-code fixtures/dart

  # The fixtures read the runtime through package:rivus_bench_rt (a path dependency, so pub get needs no download). An analyzer
  # run on one fixture shows that the import resolves, as a tool with fixtures/dart as its root sees it. A warning of the fixture itself (an unused variable) is not fatal; an unresolved import is an error.
  group "Analyze one Dart fixture"
  (cd fixtures/dart && dart pub get && dart analyze --no-fatal-warnings adjacentstrings)
  git diff --exit-code fixtures/dart

  group "Compile the committed Dart fixtures"
  check_dart_compiles

  # See "Test the Dart program take" in the `tests` part.
  group "Test the Dart program take (darttake)"
  go test -v ./harness/programs/darttake -run Dart
fi

if run_part truth; then
  # One take compared with the committed truth (no -twice): the diff is the determinism check, and a second take would double the longest step.
  group "Check the Dart truth"
  "$HARNESS" take-truth -lang dart -twice=false
  git add -N truth/dart
  git diff --exit-code truth/dart
fi
