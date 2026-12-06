# Rust call probe: what the backtrace gives, and where it does not

This is the check of the risks in DESIGN.md §8 item 6 (and §2.3, Rust) for stage 5. The runtime is
`harness/rt/rust/src/rt.rs`; its tests are `cargo test` there (unit tests on texts captured from the
toolchain in `testdata/`, and live tests in `tests/probe.rs`). Checked with rustc 1.100.0
(`0ef1bc386 2026-11-09`), edition 2024, aarch64-apple-darwin; the committed truth is made on macOS and checked on CI (linux/amd64, ubuntu-latest) by the `rust` job.
The Linux run is in: the live tests of `tests/probe.rs` passed on Linux with the parser unchanged, and `take-truth -lang rust -twice` on
Linux gave a truth identical to the one from macOS (no diff). The backtrace text parsed as-is; `testdata/` did not have to be captured again
(run 47466366873 of PR #161).

**Verdict: workable.** `std::backtrace::Backtrace::force_capture()` gives the callee, the call site and
the column on this toolchain. The option of DESIGN.md §8.6 (`#[track_caller]`, `site: null`) is not needed.
The runtime fails when it cannot attribute, never guesses.

## How `p()` reads it

`p(callee)` captures `Backtrace::force_capture()` (no `RUST_BACKTRACE` involved: `Backtrace::capture()` is
`Disabled` without it, `force_capture` is not), parses the `Display` text with `parse_backtrace` (the only
place that reads text) and calls `attribute`:

1. Find the frame of `p` itself, by its symbol (`<crate>::rt::p`, from `module_path!()`; `p` is
   `#[inline(never)]`). Frames above it are std's `Backtrace::create` internals and are dropped.
2. The next frame is the callee. It must be in the fixture file and have a line, else the run fails.
3. Walk up. The first frame in the fixture file is the site (line and column). Frames before it are
   *glue* (skipped without `via`: `core::ptr::drop_glue`, `drop_in_place`, and `<X as core::ops::function::Fn*>::call*`
   with an optional `::{shim:..}`: fn items, closures, `&F`, `Box<dyn Fn*>`) or *std* (sets `via: "std"`).
4. A frame of the runtime itself (module path of `rt.rs` followed by `::`) before any fixture frame means the
   driver called the callee (the entry): file `""`, line and column 0, no `via`.
5. No fixture and no driver frame, or a fixture frame with no line: error.

An error is kept in the run and fails it at its end (like Go's `runErr`), not raised as a panic, because a
fixture can `catch_unwind` its own panics and an attribution error must not look like one.

## Findings (end condition 5)

| Question | Finding |
|---|---|
| Can the text be parsed? | Yes. Shape: `  N: symbol` and, below it, `at path:line:col` (precompiled std prints `path:line` with no column, and some frames such as `___rust_try` have no `at` line). The text is not a stable API, so the parser is strict: frame numbers must count up, an `at` line must follow a frame without a position, and any other line is an error ("unknown backtrace line"). A bump of the toolchain that changes the shape fails the run. The pinned toolchain is the one that captured `testdata/*.txt`; the tests parse those. |
| Are columns available? | Yes, for the fixture's frames, with debug info (`debuginfo=1`, line tables, is enough). The column is the start of the call's callee name: `direct();` gives the column of `direct`, and `v.sort_by(..)` gives the column of `sort_by` (not of `v`). For `a + b` on a type with `Add` it is the column of the expression. The harness restores or checks the real column from the source the same way it does for Go (DESIGN.md §2.3). |
| Without debug info? | The symbols stay but the positions do not (`exp::probe` with no `at` line): `attribute` fails ("not called from a function of … with a known position"). Tested live (`CARGO_PROFILE_RELEASE_DEBUG=false`). On macOS the debug info of a binary built by plain `rustc -g` is packed by `dsymutil`; where that cannot run (the cage sandbox) the positions were missing until `-C split-debuginfo=unpacked` was given (Cargo's default for the dev profile is unpacked and works). |
| `#[inline(always)]`, release vs debug? | The frame of an inlined function does not disappear: the debug info describes inlined frames and `Backtrace` prints them, so `#[inline(always)]` and `#[inline]` callees are still seen, with the right site. Also with `opt-level=3` plus debug info (`tests/probe.rs` passes under `cargo test --release` with `CARGO_PROFILE_RELEASE_DEBUG=true`; the frame of `p` itself loses its position there, which is not read). The fixtures are still built in debug, as DESIGN.md says: it is the configuration that was checked most, and the one with no optimization to reorder things. Release was tried on one small set, not on all templates. Tail calls (`fn f() { probe() }`) keep their frame in debug and in release. |
| Closures and calls from inside std | A closure run by std (`Iterator::map`, `Option::map`, `Result::map_err`, `sort_by`) shows many std frames between the closure and the fixture. The first fixture frame above is the site, and `via: "std"` is set. **The site is the call that drives the iteration, not the adapter**: for `v.iter().map(f).collect()` it is the `collect` (`fixture.rs:16:10` in `testdata/std-map.txt`), not the `map`. Lazy adapters make that the honest answer; `via_entry` (the std function the source named) is taken from the source by the harness, as for Go and Dart, never from these frames. |
| `drop_in_place` / `drop_glue` | On this toolchain it is `core::ptr::drop_glue::<T>` (`core::ptr::drop_in_place` is skipped as well, in case another toolchain prints it; not seen here). The frame above it is the fixture function with the position of the **closing brace of the scope** (`}` of the block, or of the function), also while a panic unwinds (`drop-unwind`). `Drop::drop` is therefore attributed to the line that ends the scope, with no `via`. A temporary dropped at the end of a statement is attributed to the `;` that ends it (`BlockExpression#statement-temporary`; the line and column are those of the `;`, also when the statement goes over several lines). The temporary of a block's tail expression (no `;`) is attributed to the last character of that expression (`BlockExpression#tail-temporary`); the temporaries of an `if let` condition, in the then and the else path alike, to the `}` that ends the then block (`IfExpression#if-let-temporary`, `#let-chain`). An explicit `drop(x)` shows std's `core::mem::drop::<T>` frame between the glue and the fixture, so the call is `via: "std"` and the site is the start of `drop(x)`. |
| `core::ops::function`, `std::rt` | `<f as core::ops::function::Fn*>::call*` frames are the forwarding of calls through fn items, `&F`, `&dyn Fn` and `Box<dyn Fn*>` (also `::{shim:vtable#N}`). They are skipped without `via`, because the source called the function value itself (`f()`): this is an explicit call, not a std call. `std::rt::lang_start`, `__rust_begin_short_backtrace` and `std::panicking::catch_unwind` frames are only above the driver or below `main`; the walk stops at the runtime frame or the fixture frame before it reaches them. |
| Cost | The first capture takes about 6 ms (loading the debug info), then about 60–80 µs each (capture and format). A fixture of a few calls per run and about 64 runs is far below a second. |
| Threads | Backtraces work on a spawned thread, but the per-thread state of `rt.rs` does not exist there: `t`, `d` and `p` outside the thread of the run fail ("called outside a run"). Fixtures run their code in the thread of the driver (DESIGN.md §2.1: no concurrency without synchronization the template owns; a template that needs a thread must be a `nondeterministic` row or hand the state over, which is a later stage). |

## What can still be wrong (not solved by this stage)

- The frame names of std (`drop_glue`, `core::ops::function` shims, the `Box<dyn Fn>` impl) are not an API.
  A std change can add a glue frame that `is_glue` does not know; the effect is a `via: "std"` that the
  template's `implicit_calls` check (both ways, DESIGN.md §2.3) reports, not a silent wrong site. The
  captured texts in `testdata/` do not change by themselves: after a toolchain bump they must be captured again
  (they come from `testdata/capture_*.rs.txt`, a throwaway program whose `p` writes the text).
- `Drop` of a value inside a function that is itself being dropped, or a `Drop` that runs during a panic of
  another fixture function, are attributed to the frame that holds them (the closing brace); not checked
  against every template yet.
- The end of a call: the wrapper of the temporary copy is `let _a = rt::p("<id>").guard();`. The guard says
  `panic` when the thread is unwinding and was not at the entry, else `return`. A function that is left by
  `std::process::exit` or an abort does not end (and the run is over anyway). `async` bodies (the guard
  would end at the first `.await`'s creation, not at completion) are for the stage that adds `async`.
- Linux was run (the `rust` job, ubuntu-latest, linux/amd64, run 47466366873 of PR #161): the backtrace text has the shape the strict
  parser takes, so `testdata/` (captured on macOS) was not captured again, and the truth taken there equals the committed one. Another
  Linux libc or architecture is not checked.

## The debug info setting of the build (stage 8, task 00219)

A fixture with no dependency is built by `rustc` directly (`rustcArgs` in `harness/truth/rust.go`), with `-C debuginfo=1` (the same as `debug = 1` of the
committed `[profile.dev]`), `-C split-debuginfo=unpacked` on macOS (cargo's dev default; rustc's own default, `packed`, runs `dsymutil`, which the sandbox
cannot). The three fixtures with a path dependency still go through `cargo`. What each setting gave, checked with `take-truth -lang rust -only 'assert*,closure*,calls*'` on rustc 1.100.0, aarch64-apple-darwin:

| `-C debuginfo=` | result |
|---|---|
| `line-directives-only` | fails: "was not called from a function of fixture.rs with a known position" (lines only, `at :0`: no column) |
| `line-tables-only` | fails: "no frame `assert::rt::p` in the backtrace" (the symbol of the frames is not there) |
| `1` | works (the setting of the committed truth); its object is the same size as `line-tables-only` (951648 and 951744 bytes for `assert`, `0` is 885344), so a smaller setting would not have saved build time either |

`split-debuginfo=off` and `packed` fail on the Mac of the sandbox (see CI-TIME.md); nothing smaller than `1` works, so the setting is kept.
