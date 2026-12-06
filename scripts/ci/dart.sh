#!/usr/bin/env bash
# The commands of the `dart` job of .github/workflows/ci.yml (Stage 3: the Dart grammar, fixtures and truth). The lister rewrites
# grammar/dart/kinds.txt (and pub get may touch pubspec.lock), and the job fails when that differs from what is committed, so kinds.txt
# cannot be edited by hand or left stale after a bump. The same goes for the fixtures and the truth.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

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
go run ./harness/cmd/harness check-grammar -lang dart --no-todo

# Rows marked `experimental <flag>` are n/a because the syntax is behind that experiment: fail when it ships.
group "Check that the experiments are still experiments"
go run ./harness/cmd/harness check-experiments -lang dart

group "Check the Dart fixtures"
go run ./harness/cmd/harness generate -lang dart
git add -N fixtures/dart
git diff --exit-code fixtures/dart

# The scale programs (docs/G11-PLAN.md §4.2): the committed perf/dart/ must be what the generator makes, and a build and run of each
# must give the truth it claims.
group "Check the Dart scale programs"
go run ./harness/cmd/harness gen-scale -committed -lang dart
git add -N perf/
git diff --exit-code perf/

group "Check the Dart scale truth by running"
go run ./harness/cmd/harness check-scale -lang dart

# The fixtures read the runtime through package:rivus_bench_rt (a path dependency, so pub get needs no download). An analyzer
# run on one fixture shows that the import resolves, as a tool with fixtures/dart as its root sees it. A warning of the fixture itself (an unused variable) is not fatal; an unresolved import is an error.
group "Analyze one Dart fixture"
(cd fixtures/dart && dart pub get && dart analyze --no-fatal-warnings adjacentstrings)
git diff --exit-code fixtures/dart

# One take compared with the committed truth (no -twice): the diff is the determinism check, and a second take would double the longest step.
group "Check the Dart truth"
go run ./harness/cmd/harness take-truth -lang dart -twice=false
git add -N truth/dart
git diff --exit-code truth/dart
