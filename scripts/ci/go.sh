#!/usr/bin/env bash
# The commands of the `go` job of .github/workflows/ci.yml (Stage 2: the Go grammar, fixtures and truth). Each part fails when what is
# committed is stale or hand-edited. linux/amd64 is the reference platform.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

group "Vet"
go vet ./...

# harness/rt/rust is not tested here: it runs cargo (the rust job tests it). The job installs the pinned toolchain in a step before this
# script, so that TestVerifyInputsExit (`rustc -vV`, in the shared inputs hash) finds it installed; the other Rust tests of harness/truth and
# grammar/rust use the preinstalled `stable` toolchain or skip.
# -gcflags=all=-l (no inlining) is needed by harness/rt/go (rt.go, calls_test.go). TestTakeTwiceMatchesCommitted is skipped: it only repeats
# "Check the truth" below (a take and its equality with the committed files via git diff).
group "Test"
# go list runs on its own: the status of a process substitution is not checked, and a failing list must not pass with fewer packages.
all=$(go list ./harness/...)
if [ -z "$all" ]; then
  echo "error: go list ./harness/... printed no packages" >&2
  exit 1
fi
mapfile -t pkgs < <(grep -v '/harness/rt/rust$' <<<"$all" || true)
if [ "${#pkgs[@]}" -eq 0 ]; then
  echo "error: no packages to test under ./harness/..." >&2
  exit 1
fi
go test -gcflags=all=-l "${pkgs[@]}" ./grammar/... -skip '^TestTakeTwiceMatchesCommitted$'

# The locking of harness/rt/go (mu, exited) stays checked by the race detector.
group "Test the Go runtime with -race"
go test -race -gcflags=all=-l ./harness/rt/go/...

# `git add -N` makes files that were generated but never committed show in `git diff`.
# check-grammar does not diff kinds.txt, so the lister is rerun here and the diff is checked before the table is.
group "Check the grammar"
go run ./grammar/go > grammar/go/kinds.txt
go run ./grammar/go -operators > grammar/go/operators.txt
git add -N grammar/go/
git diff --exit-code grammar/go/
go run ./harness/cmd/harness check-grammar -lang go --no-todo

group "Check the fixtures"
go run ./harness/cmd/harness generate -lang go
git add -N fixtures/
git diff --exit-code fixtures/

# The scale programs (docs/G11-PLAN.md §4.2): stale or hand-edited output shows as a diff, and the committed programs are built and run.
group "Check the scale programs"
go run ./harness/cmd/harness gen-scale -committed -lang go
git add -N perf/
git diff --exit-code perf/

group "Check the scale truth by running"
go run ./harness/cmd/harness check-scale -lang go

# COVERAGE.md is not committed (it is published after merge); here it only has to render.
group "Check that the coverage renders"
go run ./harness/cmd/harness coverage -o "$RUNNER_TEMP/coverage"

# One take compared with the committed files (no -twice): the diff is the determinism check, and a second take on the same machine would double the
# step without seeing more (the nondeterministic rows are handled in the harness, rt.Repeats).
group "Check the truth"
go run ./harness/cmd/harness take-truth -lang go -twice=false
git add -N truth/
git diff --exit-code truth/
