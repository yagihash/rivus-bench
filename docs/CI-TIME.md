# CI time of the Go job

Measured from the `go` job of `.github/workflows/ci.yml` (ubuntu-latest, run 47167393808 of PR #25; step start/end timestamps from `gh run view --json jobs`). Compared with the estimate table of [DESIGN.md §6](DESIGN.md#6-ci).

> Since the commands moved to `scripts/ci/` (see [DESIGN.md §6](DESIGN.md#6-ci)), each job has one workflow step that runs its script; the steps named in the measurements below are now `::group::` parts of that script's log, not separate steps in `gh run view --json jobs`. Per-part times are read from the group timestamps in the log.

Size at the time: 24 Go fixtures (24 fixture dirs, 56 top-level functions, 49 truth files, 73 table rows, 58 kinds). The end state is about 330 fixtures and 1,600 functions.

| Step | Measured | §6 estimate (Go, at ~330 fixtures) |
|---|---|---|
| job setup, `cicd-sensor`, checkout | 12 s | not in the table |
| `setup-go` (module and build cache) | 2 s | 0.3 min |
| `go test ./...` (compiles the harness and the fixtures) | 44 s | included in "compile fixtures", 0.5 min |
| lister + `check-grammar` | 1 s | <0.1 min |
| `generate` + diff | 1 s | <0.1 min |
| `take-truth -twice` + diff (compile, run, run again) | 7 s | 0.3 min x 2 plus compile |
| post steps | 6 s | not in the table |
| **job total** | **~1 min 12 s** | **~2.5 min** |

## Projection to ~330 fixtures

Assume the variable steps grow linearly with the fixture count (x13.75 from 24) and the constant part (setup, sensor, post steps, about 20 s) does not:

| Step | Projected |
|---|---|
| `go test ./...` | ~10 min if all 44 s were per-fixture; this is an upper bound |
| `take-truth -twice` | ~1.6 min |
| lister, check-grammar, generate | ~0.3 min |

`go test ./...` is the number to watch: the measured 44 s is mostly a cold compile of the harness and its tests (fixed cost), so the true projection is lower, but it cannot be separated from one measurement. Re-measure when the fixture count has roughly doubled; if `go test` dominates, split the fixture packages from the harness tests (CI already runs with `-gcflags=all=-l`, as §6 assumes). The §6 estimate (~2.5 min) is therefore not contradicted, and the 10-minute budget holds in the projection of the other steps with a wide margin.

The committed truth (taken on macOS) was identical to what CI made: no diff on linux/amd64.

## Measured again with the split steps (run 47212505185 of PR #44)

The `go` job now has `go vet ./...`, `go test -gcflags=all=-l` without the truth take, and the truth take (`TestTakeTwiceMatchesCommitted`) as separate steps. Size: 40 Go fixtures, 81 truth files. Step times from `gh run view --json jobs`; the build cache was warm.

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout, `setup-go` | 10 s |
| `go vet ./...` | 3 s |
| `go test`, all but the truth take | 7 s |
| `go test`, committed-truth take (`-run TestTakeTwiceMatchesCommitted`) | 10 s |
| lister + `check-grammar`, `generate` + diff | 1 s |
| `take-truth -twice` + diff | 9 s |
| post steps | 3 s |
| **job total** | **43 s** |

### Projection to ~330 fixtures, per-fixture part only

Only the steps that scale with the fixture count are multiplied (x8.25 from 40, so +7.25 times the measured time); the fixed part (setup, sensor, post steps, harness tests, about 20 s) is kept as measured. All three steps contain some fixed cost, so these are upper bounds.

| Step | Measured | Projected |
|---|---|---|
| `go vet ./...` | 3 s | ~25 s |
| committed-truth take | 10 s | ~1.4 min |
| `take-truth -twice` + diff | 9 s | ~1.2 min |
| rest (fixed) | ~21 s | ~21 s |
| **job total** | 43 s | **~3.4 min** |

This is a little above the §6 estimate (~2.5 min) and well inside the 10-minute budget. The two truth takes do the same work (compile, run twice): if time matters, the second one could be dropped, since the test already compares with the committed truth.

## The Dart job (run 47241806912 of PR #60)

The `dart` job now also checks the committed Dart truth (`take-truth -lang dart`, which takes twice by default, then `git diff --exit-code truth/dart`) in its own step. Size: 288 files in `truth/dart`. GitHub Actions was degraded during this run (the API returned no step list), so the step times are taken from the first log line of each step in `gh run view --log`. The job's own run time was about 1 min 46 s; the job's reported wall time was 6 min 23 s, because the log ends at 01:17:21 and the job completed at 01:21:57; that last 4.5 minutes is not in any step and is put down to the degraded service, so it is not a measure of the job.

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 11 s |
| `setup-dart` | 10 s |
| cache restore + `dart pub get` | 2 s |
| lister (`dart run bin/list_kinds.dart`) + diff | 8 s |
| `setup-go` | 3 s |
| `go test ./harness/rt/dart` | 7 s |
| `check-grammar` | 1 s |
| `generate` + diff | <1 s |
| `take-truth -lang dart` + diff (compile, run twice) | 60 s |
| post steps | 3 s |
| **job run time** | **~1 min 46 s** |

The truth take is the largest step (57% of the job). It is far inside the 10-minute budget; no projection is made for the Dart fixture count because the number of fixtures at the end state is not fixed yet. Re-measure when the Dart fixture count has roughly doubled.

### With the Dart harness tests (run 47264516377 of PR #76)

The `dart` job now runs `go test ./harness/truth -run Dart -skip TestTakeDartMatchesCommitted` after `go test ./harness/rt/dart`, in one step ("Test the Dart runtime and truth"). `TestTakeDartMatchesCommitted` is skipped because it only compares a fresh take with the committed truth, which "Check the Dart truth" already does. Step times from the API (start to end, 1 s resolution):

| Step | Measured |
|---|---|
| `go test ./harness/rt/dart` + `go test ./harness/truth -run Dart -skip ...` | 10 s (the truth part is about 3 s of it, plus compile) |
| `take-truth -lang dart` + diff (varies between runs) | 94 s |
| **job run time** (first step to last) | **~2 min 28 s** |

## The Dart job at the final fixture count (run 47283123986 of PR #84)

The Dart table is complete (no `todo` rows), so the fixture count is final for stage 3. Size: 248 Dart fixtures (dirs in `fixtures/dart`), and 597 files in `truth/dart` (248 `calls`, 248 `cfg`, 100 `flow`, `_meta.json`). Step times from `gh run view --json jobs` (1 s resolution).

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 10 s |
| `setup-dart` | 10 s |
| cache restore + `dart pub get` | 1 s |
| lister (`dart run bin/list_kinds.dart`) + diff | 9 s |
| `setup-go` | 1 s |
| `go test ./harness/rt/dart` + `go test ./harness/truth -run Dart -skip ...` | 7 s |
| `check-grammar`, `generate` + diff | 1 s |
| `take-truth -lang dart` + diff (compile, run twice, asserts on and off) | 2 min 17 s |
| post steps | 2 s |
| **job total** (setup to complete) | **3 min 0 s** |

The truth take is 76% of the job. The truth files went from 288 (run 47241806912, take 60 s) to 597 (take 137 s); the take also now runs each fixture with asserts on and off and checks flows, so the growth is not strictly per file. The job stays well inside the 10-minute budget (about 30%). No fix is needed. If the margin ever matters, the take could compile the fixtures in parallel; that is a harness change, not a workflow change.

## The Dart truth is taken once (PR of 2026-12-04)

The `dart` job's "Check the Dart truth" step now runs `take-truth -lang dart -twice=false`: one take compared with the committed truth by `git diff --exit-code truth/dart`, instead of two takes (DESIGN.md §6). Before this the step used the default `-twice`, so it took twice (the 2 min 17 s above). Measured (run 47309537721 of this PR, step times from `gh run view --json jobs`): the step took **52 s** (was 2 min 17 s) and the `dart` job **1 min 47 s** in total (was 3 min 0 s).

## The Go job at the final fixture count (run 47361730830 of PR #141)

The Go table is complete (no `todo` rows) and the Go value flow is in, so the fixture count is final for stage 4. Size: 217 Go fixtures (dirs in `fixtures/go`: 204 grammar rows and 13 trap rows), and 530 files in `truth/go` (217 `calls`, 217 `cfg`, 95 `flow`, `_meta.json`). The run is the CI run of this PR, whose head is main (9e089dd, with all five stacked value-flow PRs merged) plus this docs change, so it has the final count. (An earlier run of main at the merge of #138 had only 68 flow files and 503 truth files, and was not used.) Step times from `gh run view --json jobs` (1 s resolution; the build cache was warm).

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 12 s |
| `setup-go` | 3 s |
| `go vet ./...` | 10 s |
| `go test`, all but the truth take | 10 s |
| `go test`, committed-truth take (`-run TestTakeTwiceMatchesCommitted`) | 68 s |
| `check-grammar`, fixtures check (`generate` + diff), coverage render | 3 s |
| `take-truth -twice` + diff (compile, run, run again) | 65 s |
| post steps | 3 s |
| **job total** (first step to complete) | **2 min 54 s** |

The two truth takes are 76% of the job, and they do the same work (the test compares a fresh take with the committed truth, `take-truth -twice` takes twice and checks `git diff`). The job is about 29% of the 10-minute budget. It is above the 43 s measured at 40 fixtures and below the ~3.4 min projected for ~330 fixtures (the final count is 217, not 330, because many kinds are `n/a` or are one row). The budget holds; no fix is needed. If the margin ever matters, a follow-up could drop the "Test the committed truth" step (the `-twice` take already compares with the committed files), which would save about 68 s; that is a workflow change and is not made here.

### The `-race` step

The `go` job has one more step, "Test the Go runtime with -race" (`go test -race -gcflags=all=-l ./harness/rt/go/...`), which keeps the locking of `harness/rt/go` checked. Locally it takes about 1.5 s of test time (about 4 s with the race build of the package); the CI step time is to be read from the run of the PR that adds it.

## The Go truth is checked once (PR #143)

The `go` job's "Test the committed truth" step (`go test ./harness/truth -run '^TestTakeTwiceMatchesCommitted$'`) is removed. The test took the truth twice, compared the takes with `Same`, and compared them with the committed files. "Check the truth" (`take-truth -lang go -twice` + `git diff --exit-code truth/`) does all of that, and also catches stale committed files; the flow run check and the trap calls check run inside `truth.Take`, which both call. The `Test` step still skips the test.

Measured (run 47378249218 of this PR, same 217 fixtures and 530 truth files; step times from `gh run view --json jobs`, 1 s resolution):

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout, `setup-go` | 11 s |
| `go vet ./...` | 4 s |
| `go test`, all but the truth take | 9 s |
| `go test -race` of `harness/rt/go` | 10 s |
| `check-grammar`, fixtures check, coverage render | 2 s |
| `take-truth -twice` + diff | 61 s |
| post steps | 3 s |
| **job total** (first step to complete) | **1 min 40 s** |

The job went from 2 min 54 s to 1 min 40 s (the removed step took 68 s). The truth take is 61% of the job.

## The Go job after the stage 4 review fixes (run 47391063254 of PR #150)

Measured on the CI run of PR #150, whose head is main at 066365c (it has #133, #134 and #132's step removal) plus this docs change. Size: 221 Go fixtures (dirs in `fixtures/go`; 217 before: 4 more, the rows that got a template), and 538 files in `truth/go` (221 `calls`, 221 `cfg`, 95 `flow`, `_meta.json`; 530 before). Step times from `gh run view --json jobs` (1 s resolution):

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout, `setup-go` | 10 s |
| `go vet ./...` | 3 s |
| `go test`, all but the truth take | 6 s |
| `go test -race` of `harness/rt/go` | 7 s |
| `check-grammar`, fixtures check, coverage render | 2 s |
| `take-truth -twice` + diff | 46 s |
| post steps | 2 s |
| **job total** (first step to complete) | **1 min 20 s** |

Compared with the run of PR #143 (217 fixtures, 1 min 40 s; the 2 min 54 s of the first measurement had the duplicate "Test the committed truth" step, 68 s, already removed there):

- The job is 20 s shorter, and the truth take 15 s shorter (61 s to 46 s) although the fixtures grew by 4 and the nondeterministic rows are now run several times (`rt.ExploreND`, 8 runs per decision sequence, and the several-ready run check). The rest of the drop is not from the changes: the other steps (`vet`, `test`, `-race`, setup) are also 1 to 3 s shorter each, so most of it is runner and cache variance, not a gain. What this measurement shows is that the new rows and runs did not make the job slower in a way that is visible at 1 s resolution.
- `rt.S` / `rt.G` are no longer in the committed fixtures (#133): `take-truth` adds them to the copy it builds, so the take does the same work as before and the fixtures check has less to compare.
- The job is about 13% of the ~10 minute budget. No fix is needed.

## The Rust job (run 47412506039 of PR #156)

The `rust` job checks the Rust grammar and table only: `grammar/rust/kinds.txt` against the lister, `check-grammar -lang rust` (364 rows, 352 kinds), and that the coverage renders with the Rust section. There are no Rust fixtures, truth or runtime tests yet; the full Rust measurement comes with them. Step times from `gh run view --json jobs` (1 s resolution):

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 10 s |
| `rustup toolchain install` (reads `rust-toolchain.toml`, with `rust-docs`) | 4 s |
| `setup-go` | 2 s |
| lister + diff, `check-grammar`, coverage render | 2 s |
| post steps | 2 s |
| **job total** (first step to complete) | **~20 s** |

## The Rust job with the runtime, fixtures and truth (run 47466366873 of PR #161)

The `rust` job now also runs the Rust parts of the harness tests (`go test ./harness/truth -run Rust -skip TestTakeRustMatchesCommitted`, `./harness/wrap -run Rust`, `./harness/traps`, with `RUSTUP_TOOLCHAIN` set from `rust-toolchain.toml`), `generate -lang rust` + `git diff --exit-code fixtures/rust`, and `take-truth -lang rust -twice` + `git diff --exit-code truth/rust`. `go test ./harness/rt/rust` (the `cargo test` of the runtime, through its Go wrapper) was already there. The truth was committed from macOS (aarch64-apple-darwin) and the take on ubuntu-latest (linux/amd64) gave no diff, so nothing in the harness had to change. No cargo cache is used: it is not needed.

Size: 18 Rust fixtures (`fixtures/rust`), 37 files in `truth/rust` (18 `calls`, 18 `cfg`, `_meta.json`; no flow yet). Step times from `gh run view --json jobs` (1 s resolution):

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 11 s |
| `rustup toolchain install` (1.100.0 with `rust-docs`) | 11 s |
| `setup-go` | 4 s |
| lister + diff, `check-grammar` | 4 s |
| `go test ./harness/rt/rust` (`cargo test`, driver) | 1 s |
| Rust parts of the harness tests (truth, wrap, traps) | 2 s |
| `generate -lang rust` + diff | <1 s |
| `take-truth -lang rust -twice` + diff (build, run, build and run again) | 5 s |
| coverage render, post steps | 4 s |
| **job total** (first step to complete) | **42 s** |

### Projection to the full Rust table (stages 6 to 8)

The Rust table has 365 grammar rows: 18 `template`, 264 `todo`, 83 `n/a` (`harness coverage`). The `n/a` rows have no fixture, so the end state has about 282 grammar fixtures, plus trap rows (Go has 13, Dart has 32; Rust has none yet, so assume about 15): **about 300 fixtures, x16.7 from 18**. Only the steps that scale with the fixture count are multiplied, and each is taken as an upper bound (they contain fixed cost):

| Step | Measured | Projected |
|---|---|---|
| `take-truth -twice` + diff | 5 s | ~85 s |
| Rust parts of the harness tests | 2 s | ~35 s (they do not grow linearly; upper bound) |
| `generate` + diff, lister, `check-grammar` | ~5 s | ~10 s |
| flow truth (stage 8, about a third of the fixtures as in Go and Dart, run check on top of the take) | none yet | +30 s |
| rest (setup, toolchain, `setup-go`, `cargo test`, post; fixed) | ~30 s | ~30 s |
| **job total** | 42 s | **~3.2 min** |

**Budget statement:** the three jobs run in parallel, so the whole CI is the longest of them. Last measured: Dart 1 min 47 s (final count), Go 1 min 20 s (final count), Rust projected at about 3.2 min at the end state. The whole CI is expected to stay within the 10-minute budget, at about a third of it. The projection is wide (it assumes the fixtures of stages 6 to 8 are as cheap to build as these 18, which are small control-flow fixtures; items, traits, closures and `async` fixtures compile a little longer). Re-measure when the Rust fixture count has roughly doubled (about 100); if the take dominates the job and passes 6 minutes, split it by fixture directory into a matrix of two `rust` jobs (grammar, runtime and tests in one, the take of the first and second half of `fixtures/rust` in the others), or drop `-twice` as the Dart job does (DESIGN.md §6): the diff against the committed truth is the determinism check.

## The Rust job at the stage 6 fixture count (run 47486444476, main at fea2a0c, 2026-12-05)

Stage 6 (Rust expressions, statements and patterns) is merged, so the Rust fixtures and truth are in. Run 47486444476 is the `CI` run of the merge of #190 on main (success; the later merge of #191, a template fix, changes no fixture count). Toolchain: 1.100.0 (0ef1bc386 2026-11-09), edition 2024, on ubuntu-latest. Size: **158 Rust fixtures** (dirs in `fixtures/rust`; 18 at stage 5) and 317 files in `truth/rust` (158 `calls`, 158 `cfg`, `_meta.json`; no flow yet, no trap rows yet). Step times from `gh run view --json jobs` (1 s resolution); the parts of "Run the Rust checks" are the `::group::` timestamps of `scripts/ci/rust.sh` in the job log.

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 12 s |
| `rustup toolchain install` (1.100.0 with `rust-docs`) | 12 s |
| `setup-go` | 3 s |
| lister + diff (`grammar/rust`, `operators.txt`) | 5 s |
| `check-grammar` | 2 s |
| `go test ./harness/rt/rust` | 2 s |
| Rust parts of the harness tests (truth, wrap, traps) | 2 s |
| `generate -lang rust` + diff | <1 s |
| `take-truth -lang rust -twice` + diff (build, run, build and run again) | 49 s |
| coverage render, post steps | ~4 s |
| **job total** (job start to complete) | **1 min 31 s** |

The whole `CI` run took 2 min 38 s (the `dart` job, 2 min 27 s, was the longest; `go` 2 min 22 s); the previous two runs of main were 2 min 30 s and 2 min 23 s. The Rust job is the shortest of the three.

Compared with stage 5 (18 fixtures, 42 s, take 5 s): the fixtures grew x8.8 and the take x9.8 (5 s to 49 s, about 0.3 s per fixture per take), so it scales linearly with the count, as projected (the projection for the end state was ~85 s for the take). The take is 54% of the job; the fixed part (setup, toolchain, `setup-go`, post) is about 30 s. The Rust parts of the harness tests did not grow (2 s). The stage 5 projection of ~3.2 min for about 300 fixtures still holds: at the stage 7 count the take is expected around 1.5 min, the job around 2.5 min.

**Budget:** the job is 15% of the ~10 minute budget, and the whole CI is about 26% of it. It is well within the budget, so no fix is made and `scripts/ci/` and `.github/workflows/` are unchanged. If the take passes 6 minutes after stages 7 and 8, the options stay those named above: drop `-twice` as the Dart job does, or split the take by fixture directory into a matrix (that one is a `.github/workflows/` change and needs the user's approval). Cargo build output is not cached: a cold build of the small fixtures is what the 49 s measures, and a cache restore would cost a part of it.

## The Rust job at the stage 7 fixture count (run 47537378896, main at 5f15b19, 2026-12-05)

Stage 7 (Rust items, types, paths, attributes, macros, closures, `async` and the std macro traps) is merged and the Rust table has no `todo` row, so the fixture count is final for the grammar rows. Run 47537378896 is the `CI` run of the merge of #243 on main (success). Toolchain 1.100.0, edition 2024, ubuntu-latest. Size: **333 Rust fixtures** (dirs in `fixtures/rust`: 319 grammar rows and 14 trap rows; 158 at stage 6) and 667 files in `truth/rust` (333 `calls`, 333 `cfg`, `_meta.json`; no flow yet). 28 of the template rows are x86_64 only, and their truth is taken in this job. Step times from `gh run view --json jobs` (1 s resolution); the parts of "Run the Rust checks" are the `::group::` timestamps of `scripts/ci/rust.sh` in the job log.

| Step | Measured |
|---|---|
| job setup, `cicd-sensor`, checkout | 15 s |
| `rustup toolchain install` (1.100.0 with `rust-docs`) | 11 s |
| `setup-go` | 4 s |
| lister + diff (`grammar/rust`, `operators.txt`) | 4 s |
| `check-grammar` | 1 s |
| `go test ./harness/rt/rust` | 1 s |
| Rust parts of the harness tests (truth, wrap, traps) | 2 s |
| `generate -lang rust` + diff | <1 s |
| `take-truth -lang rust -twice=false` + diff (build and run once) | 48 s |
| coverage render, post steps | ~5 s |
| **job total** (job start to complete) | **1 min 31 s** |

The whole `CI` run took 2 min 21 s (the `dart` job, 2 min 13 s, was the longest; `go` 1 min 42 s; `rust` 1 min 31 s).

Compared with stage 6 (158 fixtures, 1 min 31 s, take 49 s): the fixtures more than doubled (x2.1) and the take did not grow (49 s to 48 s). So the stage 6 reading of "linear in the fixture count" does not hold between these two points; the take is not dominated by a per-fixture cost that this measurement can see (the fixtures added in stage 7 are mostly small, and runner variance at 1 s resolution is a few seconds per step). Only one run was measured, so no rate per fixture is claimed. A local `take-truth -lang rust -twice` on a developer's Mac (a cold target directory per fixture, two takes) took 2 min 53 s.

**Budget:** the take is 48 s, far under the 6 minutes at which the design asks for a decision (drop `-twice`, which the job already does, or split the take by fixture directory into a matrix of `rust` jobs, a `.github/workflows/` change). The job is about 15% of the ~10 minute budget and the whole CI about 23% of it. No fix is made; `scripts/ci/` and `.github/workflows/` are unchanged. The take is expected to grow when the Rust value flow (stage 8) adds a run check on top of it; re-measure then.

## The Rust take after the first value-flow variants (stage 8 mid-point; run 47577026371, main at a219e58, 2026-12-05)

**Result: the 5 minutes is not CI. The take in CI is 63 s (the job 1 min 48 s), and the projected take at the end of stage 8 is about 65 to 71 s in CI (the table below), far under the 6 minutes at which a fix is asked for.** On the Mac of this session the take is 84 s (one take), and the flow variants do not change it. The 4 min 44 s of the developer's Mac is **not reproduced** here (see "Is the 5 minutes CI or the Mac?"), so what makes it long there is unknown. No fix is made in this task.

What was measured: the four groups of meaning tables (00206 to 00209) and the timing tool (00216) are on main. Run 47577026371 is the `CI` run (success) of the merge of #269 (`cage/00207-graceful-newt/4`, the last table merge) on main at a219e58; its `rust` job is job 145852703707, toolchain 1.100.0 (`0ef1bc386 2026-11-09`), edition 2024, ubuntu-latest (linux/amd64). The numbers of "Check the Rust truth" are the `-timings` summary that `scripts/ci/rust.sh` prints into that log (only the 20 slowest fixtures and the summary are in the log, so a CI median and p90 are **unknown**). The Mac numbers come from `take-truth -lang rust -twice=false -timings` run in the sandbox of the session, on the same commit with a clean tree (the take left `truth/` as committed).

### Is the 5 minutes CI or the Mac?

| | CI (run 47577026371) | Mac (this session's sandbox) |
|---|---|---|
| host | linux/amd64, ubuntu-latest | darwin/arm64, macOS 26.7.3 (Darwin 25.6.0), 12 logical CPUs (`os.cpu_count()`); the chip model and memory are unknown (`sysctl` is blocked in the sandbox) |
| fixtures taken | 333 (all; 28 x86_64-only rows are taken here) | 305 (the 28 `arch` rows are copied from the committed truth) |
| variants (flow) | 542, in 171 fixtures | 542, in the same 171 fixtures |
| **job** (start to complete) | **1 min 48 s** (108 s) | not applicable |
| step "Run the Rust checks" | 76 s (22:28:41 to 22:29:57) | not applicable |
| of which "Check the Rust truth" (`take-truth` + diff) | **63 s** (22:28:53.5 to 22:29:56.8; the harness says the take took 63.0 s) | **84 s** (3 takes: 83.8, 83.6, 85.0 s wall) |
| summed build seconds | 237.0 s (0.71 s per fixture) | 108 to 114 s (0.36 s per fixture) |
| summed run seconds | 10.3 s (0.031 s per fixture) | 860 to 883 s (2.8 s per fixture) |
| build share of the summed time | 96% | 11% |

(The summed seconds are wall-clock seconds of each fixture's own steps while the other workers run, so they are more than the take's wall time: 247 s over the 4 vCPUs of the runner is 63 s; 980 s over 12 CPUs is 84 s.)

The rest of the CI job (other steps of the 108 s): job setup, sensor and checkout 10 s, toolchain install 12 s, `setup-go` 3 s, and 76 s for the checks of which 63 s is the take. The other `rust` jobs of main today show the run-to-run spread: the job took between 77 s and 175 s (23 successful runs of main from c91f099 to a219e58, median about 100 s), and the step "Run the Rust checks" between 51 s and 147 s (5f15b19, the stage 7 point, was 56 s; a219e58 is 76 s). One run per point, so a difference of 20 s between two runs is inside this spread.

The Mac is **not** where the 4 min 44 s comes from, as far as this sandbox shows: one take is 84 s here, and `take-truth` defaults to `-twice=true` (two takes), so the full command is about 2 min 50 s here (the stage 7 note measured 2 min 53 s on a developer's Mac for two takes of 333 fixtures, the same as now). The developer's 4 min 44 s is about 1.7 times that. **Unknown** why: the sandbox may be faster than a normal terminal (or slower, e.g. exec checks of new binaries are done differently), the developer's machine and its load are not known, and whether that number was one take or two is not known. What can be said is that on this Mac the take does not depend on the flow variants (next sections), so they are not what made it grow between 2 min 53 s and 4 min 44 s on that machine.

A control on the Mac of the session: the same take on the stage 7 tree (`git archive 5f15b19`, 333 fixtures, no flow) took **84.5 s**, and on a219e58 **83.6 s**. So the flow variants add nothing visible to the Mac take.

### Per fixture: the 20 slowest, and the distribution

Mac (305 fixtures; second of the three takes, 83.6 s; the first, 83.8 s, has the same shape):

| # | fixture | build s | run s | total s | variants |
|---|---|---|---|---|---|
| 1 | `procedural-macros-procmacroderiveattribute--derive` | 3.33 | 3.04 | 6.37 | 0 |
| 2 | `procedural-macros-procmacroderiveattribute--helper-attribute` | 3.32 | 3.04 | 6.36 | 0 |
| 3 | `expressions-closure-expr-closureexpression--std-iterator` | 1.06 | 3.16 | 4.22 | 4 |
| 4 | `expressions-array-expr-arrayexpression--repeat` | 1.05 | 2.88 | 3.93 | 2 |
| 5 | `conditional-compilation-cfgattrattribute--derive` | 1.03 | 2.62 | 3.65 | 0 |
| 6 | `expressions-operator-expr-compoundassignmentexpression--minus-eq` | 0.32 | 3.12 | 3.44 | 5 |
| 7 | `expressions-array-expr-indexexpression--index` | 1.03 | 2.38 | 3.41 | 3 |
| 8 | `expressions-match-expr-matchexpression--binding` | 0.31 | 3.09 | 3.40 | 3 |
| 9 | `expressions-block-expr-blockexpression--value` | 0.31 | 3.05 | 3.36 | 2 |
| 10 | `expressions-block-expr-blockexpression--drop-unwind` | 0.30 | 3.06 | 3.36 | 0 |
| 11 | `items-use-declarations-usedeclaration--glob` | 0.30 | 3.00 | 3.30 | 0 |
| 12 | `patterns-referencepattern` | 0.31 | 2.99 | 3.30 | 3 |
| 13 | `types-function-pointer-barefunctiontype--basic` | 0.31 | 2.99 | 3.30 | 2 |
| 14 | `items-static-items-staticitem--no-drop` | 0.30 | 2.96 | 3.26 | 0 |
| 15 | `expressions-operator-expr-trypropagationexpression--result` | 0.32 | 2.93 | 3.24 | 4 |
| 16 | `expressions-return-expr-returnexpression--return` | 0.31 | 2.94 | 3.24 | 4 |
| 17 | `macros-by-example-macrorulesdefinition--hygiene` | 0.30 | 2.94 | 3.24 | 0 |
| 18 | `expressions-array-expr-indexexpression--index-mut` | 0.30 | 2.94 | 3.24 | 3 |
| 19 | `expressions-operator-expr-compoundassignmentexpression--bar-eq` | 0.31 | 2.92 | 3.23 | 5 |
| 20 | `expressions-range-expr-rangeinclusiveexpr` | 0.31 | 2.92 | 3.23 | 3 |

CI (333 fixtures; the 20 slowest of the log; the 19th and 20th are 0.86 and 0.85 s):

| # | fixture | build s | run s | total s | variants |
|---|---|---|---|---|---|
| 1 | `thread-two-live` | 1.04 | 0.01 | 1.05 | 0 |
| 2 | `expressions-match-expr-matchexpression--basic` | 0.96 | 0.02 | 0.99 | 4 |
| 3 | `expressions-loop-expr-predicateloopexpression--while-let-or-pattern` | 0.91 | 0.07 | 0.98 | 4 |
| 4 | `expressions-match-expr-matchexpression--binding` | 0.96 | 0.02 | 0.98 | 3 |
| 5 | `expressions-operator-expr-compoundassignmentexpression--minus-eq` | 0.93 | 0.05 | 0.97 | 5 |
| 6 | `expressions-closure-expr-closureexpression--std-iterator` | 0.83 | 0.11 | 0.94 | 4 |
| 7 | `items-generics-genericparams--mixed` | 0.89 | 0.04 | 0.93 | 2 |
| 8 | `expressions-match-expr-matchexpression--guard` | 0.88 | 0.04 | 0.93 | 4 |
| 9 | `expressions-operator-expr-compoundassignmentexpression--lt-lt-eq` | 0.84 | 0.05 | 0.89 | 5 |
| 10 | `expressions-loop-expr-breakexpression--break-value` | 0.85 | 0.04 | 0.89 | 4 |
| 11 | `expressions-match-expr-matchexpression--guard-let-chain` | 0.78 | 0.11 | 0.89 | 4 |
| 12 | `statements-letstatement--or-pattern` | 0.83 | 0.06 | 0.88 | 3 |
| 13 | `expressions-operator-expr-trypropagationexpression--result` | 0.80 | 0.08 | 0.88 | 4 |
| 14 | `expressions-return-expr-returnexpression--return-value` | 0.83 | 0.05 | 0.87 | 4 |
| 15 | `types-impl-trait-impltraittypeonebound--return` | 0.83 | 0.04 | 0.87 | 2 |
| 16 | `items-traits-trait--supertrait` | 0.79 | 0.07 | 0.87 | 2 |
| 17 | `procedural-macros-procmacroderiveattribute--derive` | 0.85 | 0.01 | 0.86 | 0 |
| 18 | `items-functions-functionparampattern--or-pattern` | 0.75 | 0.11 | 0.86 | 3 |
| 19 | `expressions-operator-expr-compoundassignmentexpression--gt-gt-eq` | 0.79 | 0.07 | 0.86 | 5 |
| 20 | `inline-assembly-registerclass` | 0.83 | 0.02 | 0.85 | 0 |

Distribution:

| | build s | run s | total s |
|---|---|---|---|
| Mac, 305 fixtures: median | 0.31 | 2.86 | 3.17 |
| Mac: p90 | 0.32 | 2.90 | 3.21 |
| Mac: max | 3.33 (the two `procmacroderiveattribute` rows, which build a proc-macro crate) | 3.16 | 6.37 |
| CI, 333 fixtures: mean (sum / count) | 0.71 | 0.031 | 0.74 |
| CI: median, p90 | unknown (not in the log) | unknown | unknown; the mean is 0.74 and the 20th slowest is 0.85, so the total is a narrow band |
| CI: max | 1.04 (`thread-two-live`) | 0.11 (`closureexpression--std-iterator`, `guard-let-chain`, `functionparampattern--or-pattern`) | 1.05 |

What the tables show: on the Mac, the distribution is a floor. Nearly every fixture builds in 0.3 s (the median and p90 differ by 0.01 s) and runs in 2.9 s, and the slow ones are the few that build more (1.0 to 1.5 s for a few rows, cause not looked at; 3.3 s for the two proc-macro rows). The 2.9 s per run does not depend on the number of variants (median run: 2.86 s with 0 variants, 2.87 s with 2, 2.85 s with 3, 2.87 s with 4, 2.82 s with 5), so it is not the flow check. A hello world built by `rustc` in the same sandbox takes 0.30 s for its first execution and 0.00 s for the next ones, so a part of the floor looks like a cost per new binary (the OS checks it at its first run); that is about a tenth of 2.9 s, and the rest of the floor is **unknown** (the run is several driver processes: the decision sequences and the flow check). In CI the floor is the build: 0.7 to 1.0 s per fixture (cargo and the link), and the runs are 0.01 to 0.11 s.

### Compared with the end of stage 7

| | stage 7 (run 47537378896, 5f15b19) | now (run 47577026371, a219e58) |
|---|---|---|
| fixtures | 333 (319 grammar rows, 14 trap rows) | 333 (no new fixture directory; 175 fixture directories changed, 171 of them got flow variants) |
| flow variants | 0 | 542 in 171 fixtures (2 to 5 per fixture, 3.2 on average; each variant is run once per source value of `FlowSources`, `-1, 6, -37, 1000`, with all decision sequences) |
| `take-truth` in CI | 48 s | 63 s (+15 s, +31%) |
| step "Run the Rust checks" | 56 s (`rust` job 1 min 31 s) | 76 s (job 1 min 48 s) |
| `take-truth` on this Mac | 84.5 s (333 fixtures in the tree; 305 taken, the 28 x86_64 rows are taken in CI only) | 83.6 s (305 fixtures taken: the same set as the control, since the 28 x86_64 rows are taken in CI only) |

- **Build per fixture.** The stage 7 run has no per-fixture numbers (the timing tool came later), so the growth of the build per fixture in CI is **unknown**; the take's 48 s on 4 vCPUs is about 190 s of work, 0.58 s per fixture if all of it were build, against 0.71 s measured now, which would be +0.13 s per fixture. That is a derived number, not a measurement, and it is within the run-to-run spread of the job. On the Mac, the build of a fixture with flow variants is no longer than one without: the sum is 0.33 s per fixture for the 171 with flow, 0.39 s for the 134 without (the latter includes the proc-macro rows). The variants add no visible build cost.
- **Run time of the flow variants.** In CI the sum of run seconds is 10.3 s for 333 fixtures. The 20 slowest runs (0.04 to 0.11 s, all fixtures with flow variants) against 0.01 to 0.02 s for the fixtures with no variant (`thread-two-live`, `procmacroderiveattribute--derive`, `registerclass`) suggest that the 171 flow fixtures cost about 0.05 s each of run time and the other 162 about 0.015 s each: about 8 s of the 10.3 s, which is 2 s of the take's wall time on 4 vCPUs. That split is an estimate from the 20 slowest and the total, not a measurement of all fixtures. On the Mac, the run seconds are 2.86 s per flow fixture and 2.77 s per fixture without: +0.08 s per fixture, 0.03 s per variant, in a number that is 97% floor (2.86 of 2.9 s).
- **So the +15 s of the take in CI** is explained only in part: about 2 s by the runs of the flow variants, the rest (13 s) is build and the runner's spread (the step that holds the take ranged over 51 to 147 s in the runs above). The measured evidence is that the flow check is small, and the only controlled comparison (the Mac, same machine) says that nothing grew.

### Mac only: debug info, `dsymutil`, and `-C split-debuginfo`

- The fixtures' dev profile has `debug = 1` (line tables, the call probe needs them, RUST-BACKTRACE.md) and no `split-debuginfo` in `Cargo.toml`; on macOS cargo's default for it is `unpacked` (the debug info stays in the object files; no `.dSYM`). The summary line says: `debuginfo 1, split-debuginfo default; dsymutil: no (no .dSYM produced)`, `dsym_found: 0` over the 305 fixtures. So **`dsymutil` is not run**, and the share of the build it takes is 0.
- Tried once each, not committed (`CARGO_PROFILE_DEV_SPLIT_DEBUGINFO` in the environment, which cargo reads over the manifest):
  - `unpacked` (the same as the default): take 85.0 s wall, build sum 110.5 s, run sum 883 s (default: 83.6 s, 108.4 s, 860 s). No difference.
  - `off`: every run fails at the first fixture's call probe ("was not called from a function of fixture.rs with a known position": the backtrace has no line positions), so there is no usable take. The wall time before the failures was 84.5 s, the same as the default.
  - `packed` (rustc runs `dsymutil`): the same failure, and 84.0 s. Whether `packed` fails because of the sandbox (the `.dSYM` is not found or not readable) or in general is **unknown**; the share of `dsymutil` in the build of `packed` is therefore **unknown**.
  Since the default does not run `dsymutil` and is the only setting that works here, there is nothing to take from the debug info format on this Mac. The linker on the Mac is the system `ld` (the default of `cc`, no `-fuse-ld`).
- Linux (CI): the summary says `linker: lld (-fuse-ld in the link command of rustc (program cc))`, `debuginfo 1`, `split-debuginfo default`; so the CI link already goes through `lld`, and switching to it is not a lever there.

### Projection to the end of stage 8, and what dominates

The coverage of main (`harness coverage`, the Rust section) says: flow truth for 171 rows, and without it 385 (n/a 223, no-value 36, same-path 33, nondeterministic 1, **todo 92**). The 333 fixtures are the 171 with flow, 36 + 33 + 1 with a reason for none, and the 92 `todo` rows. If every `todo` row gets flow truth, the end of stage 8 is **263 fixtures with flow** (92 more, x1.54), about 3.2 variants each: **about 830 variants** (542 + 290). The number of fixtures does not change.

| | now | end of stage 8 (projected) |
|---|---|---|
| fixtures / with flow / variants | 333 / 171 / 542 | 333 / 263 / about 830 |
| `take-truth` in CI | 63 s | **about 65 to 71 s** (about 2 s per 92 flow fixtures from the run estimate; 8 s if all of the +15 s since stage 7 is attributed to the flow variants: 0.09 s per flow fixture) |
| `take-truth` on this Mac | 84 s | about 85 s (+0.08 s per flow fixture / 12 CPUs, about 1 s) |
| the `rust` job in CI | 1 min 48 s | about 2 min (run-to-run spread 1 min 20 s to 2 min 50 s) |

**The projected take in CI is not over 6 minutes** (about 65 to 71 s), so no fix is asked for by these numbers, and `scripts/ci/` and `.github/workflows/` are unchanged. **What dominates:** in CI the build (96% of the summed seconds, 0.7 to 1.0 s per fixture of cargo and link; the flow variants are about 3%); on the Mac of this session the run (89%), as a floor of 2.9 s per fixture that does not depend on the variants and is not explained (a tenth of it is the first-exec cost of a new binary). The flow check of stage 8 itself is small on both. The levers for the build are the tasks after this one (condition 7.2 to 7.4); `lld` is already used, and the probe needs the line tables, so debug info cannot be dropped. The lever for a developer's Mac is not known until the 4 min 44 s is reproduced: the first thing to measure there is the per-fixture `run_s` of the `-timings` file, which says at once whether it is the floor above (the run) or the build.

## Lighter build (goals.md §3 condition 7.4; task 00219)

What changed in `take-truth -lang rust`, and what each step gave. All numbers are from the Mac of the session (darwin/arm64, 12 logical CPUs, `-twice=false -timings`, the same 305 fixtures, 542 variants); the machine was shared with other work during the runs, so **the run seconds swing by a factor of two between takes (900 to 4300 s) and wall times are not comparable between runs; the build seconds are the number to read**, and they are the one that moved. Not measured on CI (Linux) here: the next `rust` job of main will say.

| step | decision | numbers (before / after) |
|---|---|---|
| 1. `rustc` directly for a fixture with no dependency (330 of 333; the 3 with a path dependency keep `cargo`) | adopted | summed build seconds, four takes alternating (base, new, base, new): 158.7 and 136.1 s against 79.7 and 86.6 s (the first pair of the day: 107.8 s against 182.4 s, taken while the machine was loaded by other work, so not used). About 40% less build time per fixture; 0.45 s to 0.27 s per fixture on average. The wall time moved with the load of the machine and says nothing here (185 and 263 s against 167 and 375 s). Cargo's overhead (resolver, fingerprint, `cargo` and `rustc` start) is what is gone. |
| 2. Less debug info | dropped | `line-tables-only` and `line-directives-only` fail the call probe, and `debuginfo=1` has the same object size as `line-tables-only` (RUST-BACKTRACE.md, last section); `split-debuginfo=off`/`packed` fail on this Mac (above) and `dsymutil` is not run, so there is nothing to win. |
| 3. Linker | dropped | CI already links through `lld` (the summary of the `-timings` of run 47577026371: `linker: lld`); nothing to try, and no `apt` step. The Mac uses the system `ld`; `lld` is not installed there. |
| 4. Build once, run many | adopted for `-twice` | one take builds each fixture once and runs all its decision sequences and flow variants with that binary (it did before). The second take of `-twice` rebuilt every fixture; now it runs the binaries of the first (`truth.Builds`), so a developer's `take-truth -twice` costs one build pass. Both takes still run everything, so the determinism check of the runs is the same; a nondeterministic build is no longer seen by it. CI runs one take (`-twice=false`), so it gains nothing here. |

The whole take with `-twice` (default) on this Mac, after: 3 min 10 s (a loaded machine; the first take 182 s, build sum 77.9 s; the second take, with no build, took the rest of the 3 min 10 s; the load of the machine changed between the two, so no ratio is claimed). The committed truth does not change (`take-truth -lang rust -twice`: no diff but `_inputs.json`, whose hashes include `harness/truth/rust.go` and so move with any change of it).

## `take-truth -timings` (the measuring tool of goals.md §3 condition 7.1)

`harness take-truth -lang rust -timings <file>` (`-` for stderr) writes, for the first take (not the `-twice` repeat), one JSON line per fixture
(`build_s`: compile and link; `run_s`: every driver process of the fixture, the decision sequences and the flow variants with all source
values; `total_s`; `variants`), slowest first, then a summary line (host, rustc, debuginfo and `split-debuginfo` of the fixtures' dev profile,
whether a `.dSYM` is expected (`split-debuginfo=packed`) and how many were found (next to the binary or in `deps/`), the linker found from `rustc --print link-args`, the totals and the wall time of the take). The slowest 20 are
also printed as a table on stderr. The seconds are wall-clock of that fixture's own steps while the other workers run, so their sum is more
than the take's wall time. `scripts/ci/rust.sh` prints the summary in the group "Rust take-truth timings (summary)". Nothing is committed.

## The Rust take in PR mode (run 47585331963 of PR #283, 2026-12-06; an earlier run of that PR, not the run on its head commit)

PR mode (`GITHUB_EVENT_NAME=pull_request`, task 00218): `-verify-inputs` and `-skip-unchanged` took 0 fixtures and left 333 as committed (the PR changed no input); the step "Run the Rust checks" took 15 s (the full take run: 76 s) and the `rust` job 43 s (1 min 48 s).
A PR that changes the harness, `rt.rs` or the toolchain retakes all fixtures, as the full take (about 63 s).

## The Rust job at the end of stage 8 (run 47612194836, main at 2bbe765, 2026-12-06)

Run 47612194836 is the `CI` run (success) of the merge of #298 on main, the last merge of stage 8 when this was measured; it is a push, so `scripts/ci/rust.sh` is in full mode (`took 333 fixtures, left 0 as committed`). Toolchain 1.100.0, edition 2024, ubuntu-latest (linux/amd64). Size: 333 fixtures, 677 flow variants in 228 fixtures (542 at the mid-point, 0 at stage 7). Step times from `gh run view --json jobs` (1 s); the take and the summary from the job log.

| | stage 7 (47537378896) | mid-stage (47577026371) | after #272 (47599023101) | **now (47612194836)** |
|---|---|---|---|---|
| flow variants | 0 | 542 | 634 | **677** |
| `take-truth` in CI | 48 s | 63 s | 71.2 s | **56.6 s** |
| summed build s (per fixture) | not measured | 237.0 (0.71) | 267.6 (0.80) | **211.1 (0.63)** |
| summed run s | not measured | 10.3 | 14.3 | **11.9** |
| step "Run the Rust checks" | 56 s | 76 s | 87 s | **67 s** |
| the `rust` job | 1 min 31 s | 1 min 48 s | 2 min 0 s | **1 min 35 s** |
| the whole `CI` run | 2 min 21 s | not taken | not taken | **2 min 25 s** (`dart` 2 min 7 s is the longest job) |

The take is 96% build, as at the mid-point (211 of 223 summed seconds); the flow variants (the run seconds) are 5%. The job of main has varied between 77 s and 175 s (mid-point section) between runs of main, so the three right-hand columns say that the take stayed between 57 s and 71 s, not that it got faster.

**A pull request (condition 7.3).** PR mode runs `-verify-inputs` and `-skip-unchanged`.
- #297 (run 47609942775, no input changed): `took 0 fixtures, left 333 as committed`, the take 0.1 s, "Run the Rust checks" 17 s, the `rust` job 47 s.
- #298 (run 47611787374, which changed the harness's Go files, so every input hash moved): `took 28 fixtures, left 305 as committed` (the x86_64 rows, compared on their own machine; nothing was rebuilt because the PR had committed the retaken truth and index), "Run the Rust checks" 20 s, the job 47 s.
- Every PR run of the day that was looked at (a dozen, from run 47589214757 on) took 0 or only these 28. A PR run is therefore about 45 s for the job against 95 s on main. What a PR run does not do is run the truth: that is the full take on main.

**Compared with the earlier sections.** The take on main (56.6 s) is below the mid-point's 63 s and the 71 s after #272, and above the 48 s of stage 7 at the same fixture count. Between stage 7 and now the fixtures are the same and the flow variants went from 0 to 677; the take changed by +9 s (+18%), and the summed run seconds, the part that is the flow check, are 11.9 s, which is about 3 s of wall time on 4 vCPUs. The rest of the difference is the build and the runner's spread. The `rustc`-directly change of 00219 (-40% build seconds on the Mac, §"Lighter build") is not visible as a separate step on CI: the build seconds per fixture went 0.71, 0.80, 0.63 with no controlled pair, so no gain is claimed there.

**Mac of this session** (darwin/arm64, shared machine; `take-truth -lang rust -twice -timings`, 305 fixtures, 660 variants): the first take 100.1 s (summed build 242 s, run 940 s; the mid-point's 84 s had summed build 108 s), the whole command 1 min 42 s as `time` printed it. The summed build seconds are about double the 00219 measurement on the same kind of machine; the machine was loaded (00219's note says the summed seconds swing by a factor of two with load), so this is not a regression claim. The tree was clean after the take.

### Projection to the end of the first goal

- **Fixtures:** the Rust count is final for the first goal (333; stage 9 adds none), and so is the flow variant count unless the Go and Dart flow `todo` rows (113 and 148, `harness coverage`) change Rust, which they do not. So the Rust job does not grow.
- **Rust job on main:** about 1.5 to 2 min (take 55 to 70 s, setup and the other checks about 30 s); a PR about 45 s, or the full take (about the main time) when a PR changes the harness without committing the retaken truth, which CI then reports as a failure rather than takes.
- **Whole CI:** the longest job is Dart (2 min 7 s now); the Go and Dart jobs will grow when their flow `todo` rows get truth (Go and Dart each had a per-fixture cost measured in the sections above), so the end of the first goal is set by them, not by Rust. Within the 10 minute budget with a wide margin, and the take on main is far under the 6 minutes at which a CI split (a workflow change) would be asked for.

## The whole CI after the Go and Dart flow variants (G9; run 47625307351, main at 9d6c31d, 2026-12-06)

Goal G9 (condition 4). Run 47625307351 is the `CI` run (success) of the merge of #314 (`check-grammar --no-todo`, 00241) on main, after #313 (Dart statements flow, 00238) merged. It is a push, so every job ran in full mode (full truth re-take, all paths). No truth diff: the truth steps passed and `ci-ok` is green. ubuntu-latest (linux/amd64), Go 1.27.4. Times are from `gh run view --json jobs` (1 s) and the `##[group]` timestamps of the job logs.

**Size** (counted from `truth/<lang>/*.flow.jsonl` and `fixtures/<lang>`; one line is one flow variant):

| | fixtures | fixtures with flow truth | flow variants | flow `todo` rows left |
|---|---|---|---|---|
| Go | 221 | 164 | 442 | 0 (`--no-todo` is on in CI) |
| Dart | 248 | 213 | 602 | 0 |
| Rust | 333 | 228 | 677 | 0 |

**Main run (full).** The workflow took **2 min 41 s** from the trigger to `ci-ok` (07:56:29 to 07:59:10). The jobs run in parallel, so it is the longest job plus the `changes` job (about 20 s) and `ci-ok` (about 8 s).

| job | time | main parts |
|---|---|---|
| `changes` | 16 s | path filter |
| `go` | **1 min 37 s** | vet 9 s; `go test` of all packages 30 s (the harness package 20 s, `grammar/rust` 20 s in parallel); `-race` runtime 9 s; check-grammar, fixtures, coverage 2 s; **`take-truth` + flow check + diff 32 s** |
| `dart` | **2 min 11 s** | setup (`setup-dart`, cache) about 25 s; list kinds 8 s; tests of the runtime and truth 12 s; check-grammar, table, fixtures, analyze 3 s; **`take-truth` + flow check + diff 74 s** |
| `rust` | **1 min 59 s** | toolchain install 12 s; check-grammar 3 s; table 1.5 s; runtime tests 2 s; harness tests 6 s; fixtures 1 s; **`take-truth` 73 s** (summed build 269 s, summed run 18 s, 333 fixtures, 677 variants) |
| `ci-ok` | 6 s | |

The longest job is `dart`. In each of the three, the full truth take is the largest step (32 s, 74 s, 73 s), and the rest of each job is under a minute plus setup.

**A pull request run, for comparison** (run 47623470658 of #314, head ffcea44, which changed the harness; the workflow took 2 min 13 s, `changes` 21 s, `ci-ok` 3 s): `go` 1 min 22 s (truth 25 s), `dart` 1 min 41 s (truth 60 s), `rust` **50 s** (`took 0 fixtures, left 333 as committed`; the Rust take in PR mode is 0.3 s). Go and Dart retake what their input hashes say changed; as #314 changed the harness, they took more than a pure docs or template PR would (a PR that changes no input retakes none; see "The Rust take in PR mode" above for Rust's 0 s). Jobs whose paths a PR does not touch are skipped by `changes`.

**Compared with G8** (the table of "The Rust job at the end of stage 8", run 47612194836, at 677 Rust variants, the same Rust count as now):

| | G8 (47612194836) | G9 (47625307351) |
|---|---|---|
| whole `CI` run | 2 min 25 s | **2 min 41 s** |
| `dart` | 2 min 7 s | 2 min 11 s |
| `rust` | 1 min 35 s | 1 min 59 s |
| Rust `take-truth` | 56.6 s | 72.9 s |
| `go` | not measured then | 1 min 37 s |

The Rust fixtures and variants did not change between the two runs; its take went up 16 s on the runner's spread (the section above saw 57 to 71 s for the same tree, and the summed build seconds are 269 now against 211 then, so the build part moved, not the flow check). The whole run is +16 s against G8, and most of that is the runner's spread, not the Go and Dart flow variants added since: `dart`, the longest job, rose only 4 s, and `rust` rose 24 s with no change of fixtures.

**Does it fit the 10 minute budget?** Yes. The whole workflow is 2 min 41 s on main, about a quarter of the budget, and a PR is about 2 min.

**G10 (string variants roughly double the flow variants).** An upper bound that charges all of the truth step to the variants: Go truth 32 s to 64 s (`go` about 2 min 10 s), Dart truth 74 s to about 150 s (`dart` about 3 min 30 s), Rust truth 73 s to 146 s if the build doubled as well, which it does not (the build is per fixture and the string variants are variants of the existing fixtures; the flow check is 5% of the Rust take). The whole run would then be about 4 min, still under the budget, so no CI change is proposed. The slow steps to watch are the `dart` truth take (74 s) and the Rust take (73 s).

## The whole CI after the string variants (G10 condition 5; runs 47674677382 and 47674181823, main, 2026-12-06)

Goal G10 (condition 5). All string variants have merged for Go, Dart and Rust: the last were #391 (Rust string variants for the assert, dbg, format, mpsc, mutex, panic and println traps, `cba62af`) and #392, so main at `7804fcd` is the tree to measure. Both runs below are pushes to main, so every job ran in full mode (full truth re-take, all paths). ubuntu-latest (linux/amd64). Times are from `gh run view --json jobs` and the `##[group]` timestamps of the job logs. The "run" of a whole workflow is from the run's `createdAt` to the end of `ci-ok` (it includes the 20 to 30 s before `changes` starts, which G9's 2 min 41 s also included).

**Two runs, because the run on the last commit is red in the `go` job.**
- **47674677382**: main at `7804fcd` (the merge of #392, the last string variant). `rust`, `dart` and `changes` passed in full mode. The `go` job **failed in the `Test` step** (`go test ./...`): `TestVerifyInputsExit` in `harness/cmd/harness` reported `committed index: code 1, "take-truth rust: rustc -vV: exit status 1"` (the `go` job has no Rust toolchain installed; the test ran `take-truth rust`). The job stopped there, so its `take-truth` step did not run and `ci-ok` is red. This is a failure of main, not of this measurement; it is not fixed here (docs only) and is noted in the pull request.
- **47674181823**: main at `fe6c8bb` (the merge of #390), the last green run on main. It has the Go and Dart string variants complete; the Rust tree differs by #391's trap rows only (342 fixtures in both, 1229 variants against 1259 now). The `go` truth step of the final tree is taken from this run: nothing under `fixtures/go` or `truth/go` (nor `dart`) changed between the two commits; the diff is 48 files, all Rust (`fixtures/rust`, `truth/rust`, `templates/rust`).

**Size** (counted at `7804fcd` from `fixtures/<lang>` and `truth/<lang>/*.flow.jsonl`; one line is one flow variant, `type` is the line's own field):

| | fixtures | fixtures with flow truth | flow variants | int | string | G9 variants | G9 fixtures |
|---|---|---|---|---|---|---|---|
| Go | 221 | 164 | 834 | 469 | 365 | 442 | 221 |
| Dart | 250 | 215 | 1133 | 675 | 458 | 602 | 248 |
| Rust | 342 | 237 | 1259 | 734 | 525 | 677 | 333 |

The variants went up by 89% (Go), 88% (Dart) and 86% (Rust) against G9.

**Jobs.**

| job | G9 (47625307351) | G10 (47674677382, `7804fcd`) | G10 (47674181823, `fe6c8bb`) |
|---|---|---|---|
| `changes` | 16 s | 18 s | 18 s |
| `go` | 1 min 37 s | **failed after 49 s** (`Test`, above) | **1 min 39 s** |
| `dart` | 2 min 11 s | **2 min 52 s** | 2 min 43 s |
| `rust` | 1 min 59 s | **2 min 15 s** | 1 min 51 s |
| `ci-ok` | 6 s | 3 s (red) | 4 s |
| the whole `CI` run | 2 min 41 s | **3 min 45 s** (red) | **3 min 40 s** |

The longest steps (seconds from the log groups):

| step | G9 | `7804fcd` | `fe6c8bb` |
|---|---|---|---|
| Go: take-truth + flow check + diff ("Check the truth") | 32 | not run | **36** |
| Go: `go test ./...` ("Test") | 30 | 28 (until the failure) | 32 |
| Go: runtime with `-race` | 9 | | 10 |
| Dart: take-truth + flow check + diff ("Check the Dart truth") | 74 | **about 92** | about 86 |
| Dart: runtime and truth tests | 12 | 31 | 28 |
| Dart: `setup-dart` | about 25 | 19 | 21 |
| Dart: list the kinds | 8 | 8 | 8 |
| Rust: "Check the Rust truth" (take-truth, the take itself 83.4 s at `7804fcd`) | 73 | **84** | 63 |
| Rust: toolchain install | 12 | 13 | 12 |
| Rust: tests of the harness | 6 | 8 | 6 |

The Rust take at `7804fcd` is `took 342 fixtures, left 0 as committed`: 1259 variants, summed build 303 s, summed run 26.1 s, wall 83.4 s (G9: 269 s, 18 s, 72.9 s for 333 fixtures and 677 variants).

**Compared with G9.**
- The whole run is +64 s (2 min 41 s to 3 min 45 s) on the tree with all string variants; most of the rise is Dart (+41 s in the job) and the two truth steps that grew (Dart +18 s, Rust +11 s).
- The variants nearly doubled, the truth steps did not: Go +4 s (+12%), Dart +18 s (+24%), Rust +11 s (+15%). The take is per fixture (the build), and a string variant is one more function of an existing fixture, so the flow check is a small part of it, as the G9 upper bound (everything to double) said: the actual rise is a quarter of that bound for Dart and a sixth for Rust. Of the Rust take's 11 s, the nine fixtures since G9 are about 7 s of build at 0.8 s per fixture, and the rest is the runner's spread (the earlier sections saw 57 to 73 s for one tree). Between the two G10 runs the Rust take went 63 s to 84 s for 30 more variants and no new fixture, which is the same spread, not the 30 variants.
- The Dart "runtime and truth tests" step went from 12 s to 31 s (more truth to check in Dart's own tests); it is the one step that grew by a factor above 2.

**Does it fit the 10 minute budget?** Yes. The whole workflow is 3 min 45 s on main, 37% of the budget, and the longest job (`dart`, 2 min 52 s) is far under the 8 minute level at which a job would be watched. The `go` job is expected at about 1 min 40 s once its test passes (47674181823). A PR run is shorter (a job takes only the truth its inputs changed, "A pull request run" in the G9 section); it was not re-measured here.

**What to watch.** `dart` (172 s) and `rust` (135 s) are the longest, and each carries about 90 s of take-truth; the slope is about 20 s per 500 added variants for Dart and Rust, so the budget is not near. No change to the workflow is proposed and no question is asked about CI time. The red `go` job of 47674677382 (`TestVerifyInputsExit` calls `take-truth rust` where the Go job has no `rustc`) needs a separate task.

## The whole CI with the scale generators (G11 condition 4; run 47705149353, main at ae968a07, 2026-12-06)

Main at `ae968a07` has everything of G11: the committed programs, `check-scale` in the three language scripts and the smoke build at N = 1000 (#427). Run 47705149353 is the push of the merge of #426 (the smoke is in it). The job times are from `gh run view --json jobs`; the log of a run cannot be read from the sandbox (`gh run view --log` fails on its cache file), so the **times of single steps are not known** and the cost of the scale steps is given as the difference of job times and by local timings.

| job | G10 (47674181823) | main before the smoke (47704214758, `4d23b71e`) | main with the smoke (47705149353, `ae968a07`) |
|---|---|---|---|
| `changes` | 18 s | 19 s | 16 s |
| `go` | 1 min 39 s | 1 min 49 s | 1 min 45 s |
| `dart` | 2 min 43 s | 3 min 6 s | 2 min 45 s |
| `rust` | 1 min 51 s | 2 min 25 s | 2 min 14 s |
| the whole `CI` run | 3 min 40 s | 3 min 35 s | about 3 min 35 s (`ci-ok` started at 21:42:02, the run had not ended when this was written) |

**Compared with plan §6** (estimate: +5 to 10 s per job for the committed programs, the smoke +10 to 30 s per job, Dart about 180 s, the whole about 3 min 50 s):
- The whole run is not longer than G10's 3 min 40 s; the jobs are +6 s (Go), +2 s (Dart) and +23 s (Rust) against G10, which includes the runner spread (Rust took 63 to 84 s for the same take in G10).
- Dart is the longest job, 165 s, under the 180 s of the estimate. The estimates held; none was exceeded, so no change moves to the scheduled workflow.
- Local timings on one machine (4 programs at a time): `check-scale -lang go` on the 14 committed programs 8 s, `rust` 7 s; the 16 programs of N = 30 and N = 100 of one language took under 12 s together for Rust.

**Does it fit the 10 minute budget?** Yes: about 3 min 35 s, 36% of it; the longest job is 2 min 45 s.

## The real-tag truthdiff tests in the go job (G12 condition 2; task 00348, 2026-12-07)

`scripts/ci/go.sh` fetches v0.2.0, v0.3.0, v0.3.1, v0.4.0 and v0.5.0 at depth 1 (`fetch_tags`) before the Test step, so that the six
`TestReal*` / `*Tags` tests of `harness/truthdiff` run instead of skipping. Measured on a depth-1 clone (Mac, not CI): the five fetches took
about 3 s, and the six tests ran 7 s of the package's 13 s (`TestCoverageTags` 4 s, `TestV020ToWorktreePasses` 2.3 s, the rest 0.1 s each).
The estimate for the go job is therefore about +10 s; the run on the PR that added the step gives the CI number (see the PR's Testing section).

## The whole CI after G12 (G12 condition 5; run 47741895291, main at 815d443f, 2026-12-07)

The `go` job runs the G12 steps: the `truthdiff` tests with the real tags (fetched at depth 1), "Check the row keys" and "Check the version of the release PR". Job times from `gh run view --json jobs` (the step logs cannot be read from the sandbox, so the times of single steps are not known; the "Run the Go checks" step is the one step that covers them all).

| job | G11 (47705149353, `ae968a07`) | main, `160ee7e0` (47739496392) | main, `fb72a754` (47740543473) | main, `815d443f` (47741895291) |
|---|---|---|---|---|
| `go` | 1 min 45 s | 2 min 11 s | 2 min 38 s | 2 min 40 s |
| `dart` | 2 min 45 s | 2 min 40 s | 2 min 30 s | 3 min 1 s |
| `rust` | 2 min 14 s | 2 min 0 s | 1 min 55 s | 1 min 54 s |
| the whole run | about 3 min 35 s | 3 min 8 s | 3 min 4 s | 3 min 46 s |

**Compared with G12-PLAN §6** (estimate: +5 to +10 s in the `go` job, to 2 min 20 s; whole run about 3 min 35 s): the `go` job is about 20 s above the estimate on the latest run (+55 s over G11) (the real-tag tests took 7 s on a laptop, above; the rest of the difference is not attributed, since the step times are not readable). The whole run, 3 min 46 s, is about 10 s above the estimate. The longest job of every run in the table is Dart, so the `go` job did not lengthen the run. All are single runs, and the runner's spread is 20 s or more. The budget is 10 min: the run uses 38% of it. No change is proposed.

## The Dart source-kind lister once per command (G15 follow-up 2; task 00464, 2026-12-08)

`gen-programs -lang dart` and `check-grammar -lang dart -set programs` started one `dart run bin/source_kinds.dart` per program (about 37 s and 40 s in CI, per the G15 check, #578). They now start one process per command (`harness/programs/kinds.go`, grouped mode of the lister); locally each takes about 3.8 s. In CI (run 48082963698 on #580) the `combos-dart` job took 2 min 48 s (14:34:33 to 14:37:21), against 4 min 11 s before; the steps run inside one script step, so the times of the two commands alone cannot be read from the sandbox, only the job's. The whole run was about 4 min 40 s, now set by `combos-rust` (4 min 35 s).
