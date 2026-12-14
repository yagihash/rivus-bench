#!/usr/bin/env bash
# The commands of the `dart` job of .github/workflows/ci.yml (Stage 3: the Dart grammar, fixtures and truth). The lister rewrites
# grammar/dart/kinds.txt (and pub get may touch pubspec.lock), and the job fails when that differs from what is committed, so kinds.txt
# cannot be edited by hand or left stale after a bump. The same goes for the fixtures and the truth.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# `dart.sh xmod` is the `combos-xmod-dart` job (G17: a callee in another module); `dart.sh combos` is the `combos-dart` job; no argument is
# the `dart` job.
if [ "${1:-}" = async ]; then # the `combos-async-dart` job (G18: the body runs in an async or concurrent callee)
  COMBOS_BATCH=20 async_mode dart "${2:-1}" "${3:-1}" # `async <shard> <shards>`: the job is a matrix of two shards
  exit 0
fi
if [ "${1:-}" = dyn ]; then # the `combos-dyn-dart` job (G22: the callee is reached by a `dynamic` call or Function.apply)
  COMBOS_BATCH=20 dyn_mode dart "${2:-1}" "${3:-1}" # `dyn <shard> <shards>`: the job is a matrix of two shards
  exit 0
fi
if [ "${1:-}" = nest ]; then # the `combos-nest-dart` job (G23: a context inside a context)
  COMBOS_BATCH=20 nest_mode dart
  exit 0
fi
if [ "${1:-}" = xmod ]; then
  COMBOS_BATCH=20 xmod_mode dart
  exit 0
fi
if [ "${1:-}" = programs ]; then # the `programs-dart` job (G15, G19: the programs and their truth)
  # `programs [docsearch|rest]`: the job is a matrix of two parts, because docsearch alone takes about 4 minutes. No argument runs both.
  case "${2:-}" in docsearch | rest | "") ;; *) echo "dart.sh programs: unknown part '$2' (want docsearch or rest)" >&2; exit 2 ;; esac
  programs_mode dart "${2:-}"
  exit 0
fi
if [ "${1:-}" = axes ]; then # the `axes-dart` job (G24: the pairs of a flow and its control, by axis)
  axes_mode dart
  exit 0
fi
if [ "${1:-}" = stdlib ]; then # the `stdlib-dart` job (G16, G20: the std functions; shard N of M takes every Mth kind)
  stdlib_mode dart "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = combos ]; then
  COMBOS_BATCH=20 combos_mode dart
  COMBOS_BATCH=20 combos_ret_mode dart # the return direction (CI choice A)
  exit 0
fi

group "dart pub get"
(cd grammar/dart && dart pub get)

group "List the Dart kinds"
(cd grammar/dart && dart run bin/list_kinds.dart > kinds.txt)

group "Check that grammar/dart is up to date"
git diff --exit-code grammar/dart/

# The Dart runtime tests skip without dart, so they run here (the go job has no Dart).
# The harness/truth tests that need dart also skip in the go job. TestTakeDartMatchesCommitted is skipped: it only repeats "Check the Dart truth" below.
group "Test the Dart runtime and truth"
go test ./harness/rt/dart
go test ./harness/truth -run Dart -skip TestTakeDartMatchesCommitted

group "Check the Dart table"
"$HARNESS" check-grammar -lang dart --no-todo

# Rows marked `experimental <flag>` are n/a because the syntax is behind that experiment: fail when it ships.
group "Check that the experiments are still experiments"
"$HARNESS" check-experiments -lang dart

group "Check the Dart fixtures"
"$HARNESS" generate -lang dart
git add -N fixtures/dart
git diff --exit-code fixtures/dart

# The scale programs: the committed perf/dart/ must be what the generator makes, and a build and run of each
# must give the truth it claims.
group "Check the Dart scale programs"
"$HARNESS" gen-scale -committed -lang dart
git add -N perf/dart/
git diff --exit-code perf/dart/

group "Check the Dart scale truth by running"
"$HARNESS" check-scale -lang dart

# The smoke build: every shape at N = 1000 (int lane), and chain and dispatch at -n 1000 -pkgs 100, are
# generated and built in parallel, not run. A shape that does not build at 1000 gets a cap in scale.Limits, with the reason.
group "Scale smoke: build every shape at N = 1000"
smoke="$RUNNER_TEMP/scale-smoke-dart"
rm -rf "$smoke"
mkdir -p "$smoke"
go build -o "$smoke/harness" ./harness/cmd/harness
smoke_build() { # smoke_build <name> <gen-scale flags>: generate into $smoke/<name> and build it
  local name=$1
  shift
  "$smoke/harness" gen-scale -lang dart -n 1000 -type int -out "$smoke/$name" "$@" &&
    (cd "$smoke/$name" && dart compile kernel -o "$smoke/$name.dill" bench.dart)
}
smoke_pids=()
smoke_names=()
for shape in chain scc callsites nest dispatch closure; do
  smoke_build "$shape" -shape "$shape" >"$smoke/$shape.log" 2>&1 &
  smoke_pids+=($!)
  smoke_names+=("$shape")
done
for shape in chain dispatch; do
  smoke_build "$shape-p100" -shape "$shape" -pkgs 100 >"$smoke/$shape-p100.log" 2>&1 &
  smoke_pids+=($!)
  smoke_names+=("$shape-p100")
done
smoke_failed=0
for i in "${!smoke_pids[@]}"; do
  if ! wait "${smoke_pids[$i]}"; then
    echo "::error::scale smoke: ${smoke_names[$i]} does not build at N = 1000"
    tail -n 40 "$smoke/${smoke_names[$i]}.log"
    smoke_failed=1
  fi
done
[ "$smoke_failed" = 0 ]

# The fixtures read the runtime through package:rivus_bench_rt (a path dependency, so pub get needs no download). An analyzer
# run on one fixture shows that the import resolves, as a tool with fixtures/dart as its root sees it. A warning of the fixture itself (an unused variable) is not fatal; an unresolved import is an error.
group "Analyze one Dart fixture"
(cd fixtures/dart && dart pub get && dart analyze --no-fatal-warnings adjacentstrings)
git diff --exit-code fixtures/dart

# One take compared with the committed truth (no -twice): the diff is the determinism check, and a second take would double the longest step.
group "Check the Dart truth"
"$HARNESS" take-truth -lang dart -twice=false
git add -N truth/dart
git diff --exit-code truth/dart
