#!/usr/bin/env bash
# The commands of the `rust` job of .github/workflows/ci.yml (Stage 5: the Rust grammar, fixtures and truth). The toolchain of
# rust-toolchain.toml is installed by a step of the job before this script. The lister rewrites grammar/rust/kinds.txt and operators.txt (the variants split by machine) from the Reference
# in the `rust-docs` component of that toolchain, and the job fails when that differs from what is committed.
set -euo pipefail
. "$(dirname "$0")/lib.sh"

group "Check that grammar/rust is up to date"
# Write to a temp file and move it: a shell redirect onto kinds.txt would empty the baseline of the lister's drop check before it runs.
go run ./grammar/rust > "$RUNNER_TEMP/kinds.txt"
mv "$RUNNER_TEMP/kinds.txt" grammar/rust/kinds.txt
go run ./grammar/rust -operators > grammar/rust/operators.txt
git add -N grammar/rust/
git diff --exit-code grammar/rust/

group "Check the Rust table"
go run ./harness/cmd/harness check-grammar -lang rust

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
go run ./harness/cmd/harness generate -lang rust
git add -N fixtures/rust
git diff --exit-code fixtures/rust

# The truth is committed from macOS and checked here on linux/amd64. One take compared with the committed files (no -twice): the diff is the
# determinism check, and a second take on the same machine would double the longest step without seeing more (a toolchain change moves the truth
# only against the committed files; the rows that are nondeterministic are handled in the harness, rt.Repeats). The truth of a row with `arch`
# (inline assembly, x86_64 only) is taken only on its machine: here, not on a developer's Mac. A take on the Mac leaves those files as committed,
# so a diff here that is only about them is committed from the patch in the log (check_clean in lib.sh).
group "Check the Rust truth"
go run ./harness/cmd/harness take-truth -lang rust -twice=false -timings "$RUNNER_TEMP/rust-timings.jsonl"
check_clean truth/rust

# docs/goals.md §3 condition 7.1: the build and run seconds per fixture. take-truth printed the slowest 20 as a table on its stderr above (once);
# here only the summary line (JSON) with the host, rustc, debuginfo / dsymutil and the linker. Only measures; nothing here fails the job.
group "Rust take-truth timings (summary)"
tail -n 1 "$RUNNER_TEMP/rust-timings.jsonl"

# COVERAGE.md is not committed; here it only has to render, with the Rust section.
group "Check that the coverage renders with the Rust section"
go run ./harness/cmd/harness coverage -o "$RUNNER_TEMP/coverage"
grep -q '^## Rust$' "$RUNNER_TEMP/coverage/COVERAGE.md"
