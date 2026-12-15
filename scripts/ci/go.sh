#!/usr/bin/env bash
# The commands of the `go` and `truth-go` jobs of .github/workflows/ci.yml (Stage 2: the Go tests, grammar, fixtures and truth). Each part fails when what is
# committed is stale or hand-edited. linux/amd64 is the reference platform.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# `go.sh xmod` is the `combos-xmod-go` job (G17: a callee in another module); `go.sh combos` is the `combos-go` job; `go.sh truth` is the
# `truth-go` job (the grammar, fixtures, scale programs and the truth take); no argument is the `go` job (vet and the tests).
if [ "${1:-}" = async ]; then # the `combos-async-go` job (G18: the body runs in an async or concurrent callee)
  COMBOS_BATCH=40 async_mode go
  exit 0
fi
if [ "${1:-}" = dyn ]; then # the `combos-dyn-go` job (G22: the callee is reached by reflect)
  COMBOS_BATCH=40 dyn_mode go "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = nest ]; then # the `combos-nest-go` job (G23: a context inside a context)
  COMBOS_BATCH=40 nest_mode go
  exit 0
fi
if [ "${1:-}" = xmod ]; then
  COMBOS_BATCH=40 xmod_mode go
  exit 0
fi
if [ "${1:-}" = axes ]; then # the `axes-go` job (G24: the pairs of a flow and its control, by axis)
  axes_mode go
  exit 0
fi
if [ "${1:-}" = codegen ]; then # the `codegen-go` job (G29: generated code and macros)
  if [ -d codegen/go/fixtures ]; then
    # Our generator (codegen/go/gen) writes each fixture_gen.go: what it writes is what is committed.
    group "Check that go generate writes the committed files"
    go generate ./codegen/go/fixtures/...
    check_clean codegen/go
  fi
  codegen_mode go
  exit 0
fi
if [ "${1:-}" = programs ]; then # the `programs-go` job (G15, G19: the programs and their truth)
  programs_mode go
  exit 0
fi
if [ "${1:-}" = stdlib ]; then # the `stdlib-go` job (G16, G20: the std functions; shard N of M takes every Mth kind)
  stdlib_mode go "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = combos ]; then
  # In batches: the job was killed (exit 143) in one take of all the fixtures; the batches also log where it stops.
  COMBOS_BATCH=40 combos_mode go
  COMBOS_BATCH=40 combos_ret_mode go # the return direction (CI choice A)
  exit 0
fi

# The `go` job: vet and the tests. Split from the takes (`truth`) to keep each job under 6 minutes (the user, 2026-12-10), and then into
# <shards> shards (`go.sh <shard> <shards>`, CI-TIME 2026-12-15: one job took 6.4 min). Shard 1 runs the static checks and the script
# tests, the last shard fetches the tags and runs the real-tag tests and the race detector; every shard tests every <shards>th package of
# the sorted list, and each checks that the shards together hold each package exactly once (shard_packages).
tests_mode() {
  local shard=${1:-1} shards=${2:-1}
  if [ "$shard" -lt 1 ] || [ "$shard" -gt "$shards" ]; then
    echo "error: shard $shard is not in 1..$shards" >&2
    exit 1
  fi

  if [ "$shard" = 1 ]; then
    group "Vet"
    go vet ./...

    # No hand-written Go file is left unformatted (-l lists them; a list is a failure). The generated trees and the testdata of the
    # harness (templates with {{ }}) are not gofmt-clean on purpose.
    group "gofmt"
    unformatted=$(git ls-files -z -- 'harness/*.go' 'grammar/*.go' ':!:**/testdata/**' | xargs -0 gofmt -l)
    if [ -n "$unformatted" ]; then
      echo "::error::these files are not gofmt-formatted (run gofmt -w):"
      echo "$unformatted"
      exit 1
    fi

    group "Check that _meta.json agrees with the pins"
    ./scripts/ci/check-meta-pins.sh go

    group "Test scripts/release-notes.sh and scripts/release-assets.sh"
    ./scripts/ci/release-notes_test.sh
    ./scripts/ci/release-assets_test.sh
    ./scripts/ci/release-version_test.sh
    ./scripts/ci/check-meta-pins_test.sh
    ./scripts/ci/pr-size_test.sh
  fi

  # harness/rt/rust is not tested here: it runs cargo (the rust job tests it). The job installs the pinned toolchain in a step before this
  # script, so that TestVerifyInputsExit (`rustc -vV`, in the shared inputs hash) finds it installed; the other Rust tests of harness/truth and
  # grammar/rust use the preinstalled `stable` toolchain or skip.
  # -gcflags=all=-l (no inlining) is needed by harness/rt/go (rt.go, calls_test.go). TestTakeTwiceMatchesCommitted is skipped: it only repeats
  # "Check the truth" below (a take and its equality with the committed files via git diff).
  # The real-tag tests of harness/truthdiff (the numbers between v0.2.0 ... v0.5.0) skip when a tag is absent; the checkout has no tags, so
  # they are fetched here (depth 1: only their trees are read; the PR-reason git log degrades to unknown). A fork without tags skips them.
  real_tag_tests='^(TestCallsRealV040ToV050|TestCfgReal|TestCoverageTags|TestV020ToWorktreePasses|TestRealBodilessV031ToV040|TestRealPerfV040ToV050)$'
  tags_ok=1
  if [ "$shard" = "$shards" ]; then
    group "Fetch the release tags of the truthdiff tests"
    fetch_tags v0.2.0 v0.3.0 v0.3.1 v0.4.0 v0.5.0 || { tags_ok=0; echo "tags missing (a fork?): the real-tag tests skip"; }
  fi

  group "Test (shard $shard of $shards)"
  # go list runs on its own: the status of a process substitution is not checked, and a failing list must not pass with fewer packages.
  all=$(go list ./harness/... ./grammar/... ./codegen/go/gen/...)
  if [ -z "$all" ]; then
    echo "error: go list printed no packages" >&2
    exit 1
  fi
  all=$(grep -v '/harness/rt/rust$' <<<"$all" | sort || true)
  shard_packages_check "$all" "$shards"
  mapfile -t pkgs < <(shard_packages "$all" "$shard" "$shards")
  if [ "${#pkgs[@]}" -eq 0 ]; then
    echo "error: no packages to test in shard $shard of $shards" >&2
    exit 1
  fi
  go test -gcflags=all=-l "${pkgs[@]}" -skip "^TestTakeTwiceMatchesCommitted\$|$real_tag_tests"

  if [ "$shard" = "$shards" ]; then
    # The real-tag tests run on their own with -v, so that the log shows each PASS; with the tags they must not skip.
    group "Test the real-tag truthdiff tests"
    go test -count=1 -gcflags=all=-l -v -run "$real_tag_tests" ./harness/truthdiff | tee "$RUNNER_TEMP/real-tags.log"
    if [ "$tags_ok" = 1 ] && grep -q -- '--- SKIP' "$RUNNER_TEMP/real-tags.log"; then
      echo "::error::a real-tag test skipped although the tags were fetched"
      exit 1
    fi

    # The locking of harness/rt/go (mu, exited) stays checked by the race detector.
    group "Test the Go runtime with -race"
    go test -race -gcflags=all=-l ./harness/rt/go/...
  fi
}

# `shard_packages <packages> <shard> <shards>` prints every <shards>th package of the sorted list, from the <shard>th (1-based).
shard_packages() {
  printf '%s\n' "$1" | awk -v s="$2" -v n="$3" 'NR % n == s % n'
}

# `shard_packages_check <packages> <shards>` fails unless the shards together list each package exactly once.
shard_packages_check() {
  local want got s
  want=$(printf '%s\n' "$1" | sort)
  got=$(for s in $(seq 1 "$2"); do shard_packages "$1" "$s" "$2"; done | sort)
  if [ "$want" != "$got" ]; then
    echo "::error::the $2 shards do not list every package exactly once"
    diff <(printf '%s\n' "$want") <(printf '%s\n' "$got") || true
    exit 1
  fi
}

# The `truth-go` job: checks that what is committed (grammar, keys, fixtures, scale programs, truth) is what the harness makes.
truth_mode() {
  # `git add -N` makes files that were generated but never committed show in `git diff`.
  # check-grammar does not diff kinds.txt, so the lister is rerun here and the diff is checked before the table is.
  group "Check the grammar"
  go run ./grammar/go > grammar/go/kinds.txt
  go run ./grammar/go -operators > grammar/go/operators.txt
  git add -N grammar/go/
  git diff --exit-code grammar/go/
  "$HARNESS" check-grammar -lang go --no-todo

  # The ID rule: a row key of the latest tag must still be there, or be listed in release/key-changes.json.
  group "Check the row keys"
  tag=$(latest_tag)
  if [ -z "$tag" ]; then
    echo "no v* tag on origin (a fork?): skipped"
  else
    "$HARNESS" truth-diff -check-keys -old "$tag" -new WORKTREE -allow release/key-changes.json
  fi

  # The reason rule: every truth change since the latest tag has a reason (the PR title, a `Truth-Reason` trailer,
  # or release/reasons.json). Pull requests only: main's own push must not fail on what a PR let through.
  if [ "${GITHUB_EVENT_NAME:-}" = pull_request ] && [ -n "$tag" ]; then
    group "Check the reasons of the truth changes"
    # A pull request is checked out as GitHub's merge commit: HEAD^1 is its base, so the diff is the PR's own.
    "$HARNESS" truth-diff -check-reasons -old HEAD^1 -new HEAD -pr-title "${PR_TITLE:-}" -reasons release/reasons.json
  fi

  # The release PR of tagpr (Release for vX.Y.Z): a patch version fails when the truth changed. Other PRs pass.
  group "Check the version of the release PR"
  ./scripts/ci/release-version.sh "${GITHUB_EVENT_PATH:-/dev/null}" "$tag"

  group "Check the fixtures"
  "$HARNESS" generate -lang go
  git add -N fixtures/
  git diff --exit-code fixtures/

  # The scale programs: stale or hand-edited output shows as a diff, and the committed programs are built and run.
  group "Check the scale programs"
  "$HARNESS" gen-scale -committed -lang go
  git add -N perf/go/
  git diff --exit-code perf/go/

  group "Check the scale truth by running"
  "$HARNESS" check-scale -lang go

  go_smoke_build() { go build -o /dev/null ./...; }
  scale_smoke go go_smoke_build

  # COVERAGE.md is not committed (it is published after merge); here it only has to render.
  group "Check that the coverage renders"
  "$HARNESS" coverage -o "$RUNNER_TEMP/coverage"

  # One take compared with the committed files (no -twice): the diff is the determinism check, and a second take on the same machine would double the
  # step without seeing more (the nondeterministic rows are handled in the harness, rt.Repeats).
  group "Check the truth"
  "$HARNESS" take-truth -lang go -twice=false
  git add -N truth/
  git diff --exit-code truth/
}

if [ "${1:-}" = truth ]; then
  truth_mode
else
  tests_mode "${1:-1}" "${2:-1}"
fi
