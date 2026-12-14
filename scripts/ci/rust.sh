#!/usr/bin/env bash
# The commands of the `rust` job of .github/workflows/ci.yml (Stage 5: the Rust grammar, fixtures and truth). The toolchain of
# rust-toolchain.toml is installed by a step of the job before this script. The lister rewrites grammar/rust/kinds.txt and operators.txt (the variants split by machine) from the Reference
# in the `rust-docs` component of that toolchain, and the job fails when that differs from what is committed.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

# `rust.sh xmod` is the `combos-xmod-rust` job (G17: a callee in another module); `rust.sh combos` is the `combos-rust` job; no argument is
# the `rust` job.
if [ "${1:-}" = async ]; then # the `combos-async-rust` job (G18: the body runs in an async or concurrent callee)
  COMBOS_BATCH=30 async_mode rust "${2:-1}" "${3:-1}" # `async <shard> <shards>`: the job is a matrix of three shards
  exit 0
fi
if [ "${1:-}" = dyn ]; then # the `combos-dyn-rust` job (G22: the callee is reached through `dyn Any`)
  COMBOS_BATCH=30 dyn_mode rust "${2:-1}" "${3:-1}" # `dyn <shard> <shards>`: the job is a matrix of two shards
  exit 0
fi
if [ "${1:-}" = nest ]; then # the `combos-nest-rust` job (G23: a context inside a context)
  COMBOS_BATCH=30 nest_mode rust
  exit 0
fi
if [ "${1:-}" = xmod ]; then
  COMBOS_BATCH=30 xmod_mode rust
  exit 0
fi
if [ "${1:-}" = programs ]; then # the `programs-rust` job (G15, G19: the programs and their truth)
  # `programs [docsearch|rest]`: the job is a matrix of two parts, because the whole job took 7 minutes. No argument runs both.
  case "${2:-}" in docsearch | rest | "") ;; *) echo "rust.sh programs: unknown part '$2' (want docsearch or rest)" >&2; exit 2 ;; esac
  programs_mode rust "${2:-}"
  exit 0
fi
if [ "${1:-}" = axes ]; then # the `axes-rust` job (G24: the pairs of a flow and its control, by axis)
  axes_mode rust
  exit 0
fi
if [ "${1:-}" = stdlib ]; then # the `stdlib-rust` job (G16, G20: the std functions; shard N of M takes every Mth kind)
  stdlib_mode rust "${2:-1}" "${3:-1}"
  exit 0
fi
if [ "${1:-}" = combos ]; then
  # `combos [base|ret]`: the job is a matrix of the two parts. The split was made ahead of the probe pass of the control rows (#744),
  # which would have put the whole job past 6 minutes; each part now takes about 3-4 minutes. No argument runs both.
  case "${2:-}" in base | ret | "") ;; *) echo "rust.sh combos: unknown part '$2' (want base or ret)" >&2; exit 2 ;; esac
  [ "${2:-base}" = ret ] || COMBOS_BATCH=30 combos_mode rust
  [ "${2:-ret}" = base ] || COMBOS_BATCH=30 combos_ret_mode rust # the return direction (CI choice A)
  exit 0
fi
. "$(dirname "$0")/rust-mode.sh"

group "Test the mode of the Rust truth check"
./scripts/ci/rust-mode_test.sh

group "Check that grammar/rust is up to date"
# Write to a temp file and move it: a shell redirect onto kinds.txt would empty the baseline of the lister's drop check before it runs.
go run ./grammar/rust > "$RUNNER_TEMP/kinds.txt"
mv "$RUNNER_TEMP/kinds.txt" grammar/rust/kinds.txt
go run ./grammar/rust -operators > grammar/rust/operators.txt
git add -N grammar/rust/
git diff --exit-code grammar/rust/

group "Check the Rust table"
"$HARNESS" check-grammar -lang rust --no-todo

# The Rust runtime (unit tests of rt.rs and the driver), on the toolchain installed by the job. The go job does not run it.
group "Test the Rust runtime"
go test ./harness/rt/rust

# The Rust parts of the harness tests (resolver, projections, take, wrap, the trap rows' fixtures). They use the pinned toolchain here
# (RUSTUP_TOOLCHAIN from rust-toolchain.toml; without it they use `stable`, see needCargo). TestTakeRustMatchesCommitted is skipped: it only repeats
# "Check the Rust truth" below. The trap check covers the Rust trap rows (std macros, threads) as it does Go's and Dart's: the
# calls of a row's implicit_calls kinds are in the committed truth.
group "Test the Rust parts of the harness"
# The variable is set for these three commands only; the other parts get the pin from rust-toolchain.toml, as cargo runs in the repository.
toolchain=$(sed -n 's/^channel *= *"\(.*\)"/\1/p' rust-toolchain.toml)
if ! [[ "$toolchain" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
  echo "error: cannot read a version from the channel line of rust-toolchain.toml (got '$toolchain')" >&2
  exit 1
fi
echo "toolchain: $toolchain"
RUSTUP_TOOLCHAIN=$toolchain go test ./harness/truth -run Rust -skip TestTakeRustMatchesCommitted
RUSTUP_TOOLCHAIN=$toolchain go test ./harness/wrap -run Rust
RUSTUP_TOOLCHAIN=$toolchain go test ./harness/traps

group "Check the Rust fixtures"
"$HARNESS" generate -lang rust
git add -N fixtures/rust
git diff --exit-code fixtures/rust

# The scale programs: the committed perf/rust programs are what the generator makes, and they build and have the truth they claim.
group "Check the Rust scale programs"
"$HARNESS" gen-scale -committed -lang rust
git add -N perf/rust
git diff --exit-code perf/rust

group "Check the Rust scale truth by running"
"$HARNESS" check-scale -lang rust

# The smoke build: every shape at N = 1000 (int lane), and chain and dispatch at -n 1000 -pkgs 100, are
# generated and built in parallel, not run. A shape that does not build at 1000 gets a cap in scale.Limits, with the reason.
group "Scale smoke: build every shape at N = 1000"
smoke="$RUNNER_TEMP/scale-smoke-rust"
rm -rf "$smoke"
mkdir -p "$smoke"
go build -o "$smoke/harness" ./harness/cmd/harness
smoke_build() { # smoke_build <name> <gen-scale flags>: generate into $smoke/<name> and build it
  local name=$1
  shift
  "$smoke/harness" gen-scale -lang rust -n 1000 -type int -out "$smoke/$name" "$@" &&
    (cd "$smoke/$name" && rustc --edition=2024 --crate-type=bin --crate-name=scalebench -C opt-level=0 -C debuginfo=1 -C debug-assertions=on -C overflow-checks=on -C panic=unwind --color=never -o "$smoke/$name.bin" main.rs)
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

# The truth is committed from macOS and checked here on linux/amd64. One take compared with the committed files (no -twice): the diff is the
# determinism check, and a second take on the same machine would double the longest step without seeing more (a toolchain change moves the truth
# only against the committed files; the rows that are nondeterministic are handled in the harness, rt.Repeats). The truth of a row with `arch`
# (inline assembly, x86_64 only) is taken only on its machine: here, not on a developer's Mac. A take on the Mac leaves those files as committed,
# so a diff here that is only about them is committed from the patch in the log (check_clean in lib.sh).
# Two modes (rust_take_mode in rust-mode.sh, from GITHUB_EVENT_NAME; docs/SPEC.md §6):
#   pr:   `-verify-inputs` (the hashes in truth/rust agree with the inputs), then `-skip-unchanged`: only the fixtures whose input
#         hash differs from the index are built and run, the rest stay as committed. A change to the harness, rt.rs or the toolchain changes
#         the shared hash of the index, so it retakes everything: that is intended.
#         When the shared hash differs from the base's, the `arch` rows are taken again too (they are taken only here).
#   full: every fixture (push to main, workflow_dispatch, schedule, a local run). Only this is the check of determinism, and of the hashes.
group "Check the Rust truth"
mode=$(rust_take_mode)
echo "Rust truth mode: $mode (GITHUB_EVENT_NAME=${GITHUB_EVENT_NAME:-})"
timings="${RUNNER_TEMP:-${TMPDIR:-/tmp}}/rust-timings.jsonl"
rm -f "$timings"
if [ "$mode" = pr ]; then
  "$HARNESS" take-truth -lang rust -verify-inputs
  # The audit: 24 fixtures that -skip-unchanged keeps are taken too (picked by sha256 of the head of the pull request + id). The job fails, naming the
  # fixture, when its truth differs from the committed one: an input that the hash does not cover (harness/truth/inputs.go).
  audit_seed=$(git rev-parse HEAD^2 2>/dev/null || git rev-parse HEAD)
  "$HARNESS" take-truth -lang rust -twice=false -skip-unchanged -audit-inputs 24 -audit-seed "$audit_seed" -timings "$timings"
  # The `arch` rows are taken only on linux/amd64, and their index entries do not depend on the shared hash, so a change of the harness,
  # the runtime or the toolchain (the `shared` hash of the index differs from the base's) is checked here: take their truth again.
  # The checkout of a pull request is the merge commit; its first parent is the base.
  git show HEAD^1:truth/rust/_inputs.json > "$RUNNER_TEMP/base-inputs.json" 2>/dev/null || : > "$RUNNER_TEMP/base-inputs.json"
  if rust_shared_changed "$RUNNER_TEMP/base-inputs.json" truth/rust/_inputs.json; then
    group "The shared inputs changed: take the truth of the arch rows again"
    "$HARNESS" take-truth -lang rust -twice=false -arch-only
    git add -N truth/rust
    if ! git diff --quiet -- truth/rust; then
      echo "The shared inputs (the harness, rt.rs or the toolchain) changed and the truth of these arch rows changed with them; these files:"
      git diff --name-only -- truth/rust
    fi
  else
    # The truth of a fixture is a function of its inputs: a truth file that changed while its fixture's input hash did not was edited by hand
    # (or is stale), and -skip-unchanged would leave it as it is. With the shared hash changed every truth may change, so this is only here.
    edited=$(git diff --name-only HEAD^1 HEAD -- truth/rust | rust_hand_edited HEAD^1 HEAD)
    if [ -n "$edited" ]; then
      echo "::error::The truth of these fixtures changed but their input hash (truth/rust/<id>.inputs) did not (a hand edit?): take it again with take-truth -lang rust -only <id> and commit the result:"
      echo "$edited"
      exit 1
    fi
  fi
else
  "$HARNESS" take-truth -lang rust -twice=false -timings "$timings"
fi
check_clean truth/rust

# docs/goals.md §3 condition 7.1: the build and run seconds per fixture. take-truth printed the slowest 20 as a table on its stderr above (once);
# here only the summary line (JSON) with the host, rustc, debuginfo / dsymutil and the linker. Only measures; nothing here fails the job.
group "Rust take-truth timings (summary)"
echo "mode: $mode (the counts of fixtures taken and left as committed are in the line 'take-truth rust: took ...' above)"
if [ -s "$timings" ]; then
  tail -n 1 "$timings"
else
  echo "no fixture was taken, so there are no timings"
fi

# COVERAGE.md is not committed; here it only has to render, with the Rust section.
group "Check that the coverage renders with the Rust section"
"$HARNESS" coverage -o "$RUNNER_TEMP/coverage"
grep -q '^## Rust$' "$RUNNER_TEMP/coverage/COVERAGE.md"
