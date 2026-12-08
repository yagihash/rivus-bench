# G15 plan: realistic synthetic programs (layers stacked: entry → validation → service → repository → outbound write)

Status: a plan, docs only. No template, fixture, truth, harness, CI or DESIGN.md change. The operator shows it to the user; **no other G15 task is queued until the user has reviewed it** (questions: section 7).

G13 and G14 add one context to one flow: a table of syntax × context ([G13-PLAN.md](G13-PLAN.md), [G14-PLAN.md](G14-PLAN.md), DESIGN.md §5b, §5c). Real code stacks the layers. G15 adds **a few medium-sized synthetic programs per language** in which the contexts are stacked and several sources and sinks share one program, with the truth "which source reaches which sink, and which does not" taken by running. It reuses what G13/G14 fixed and does not repeat it: the marks and `d()`/decision walk (DESIGN.md §2), `flow_sources` and the "the sink changes when only the source changes" rule (§4), the calls truth taken from the flow runs, the context names and hop names (§5b), `n/a` rules, CI jobs `combos-<lang>` ([G14-PLAN.md](G14-PLAN.md) §5.2 choice A), one minor release per language. This is **not** G11 ([SCALE.md](SCALE.md)): the scale generators make one regular shape at a chosen size N for measuring time and memory, and their rows are samples; a G15 program has a fixed size, a different structure in each layer, and a complete account of its sources and sinks.

Sources read: DESIGN.md §2 to §6, §5b, §5c, "G13 check", "G14 check" and its `go` job follow-up; `docs/SCALE.md`; `harness/combos`, `harness/scale`, `harness/truth` (file list), `combos/<lang>/_meta.json`; main at `dfbf99cf` (2026-12-08). **Measured** (a count of the committed tree, no run): the G13 plus G14 fixtures are 248,188 lines of Go in 328 fixtures, 247,504 of Dart in 424, 373,446 of Rust in 450; a fixture is about 750 lines with its driver and carriers. Times are **reasoned** from the CI run times in the G14 check (no program exists yet); the first program task measures them (section 5).

## 1. Programs

### 1.1 How many, which shape, how big

**Four programs per language** (the goal's guide is 3 to 5), the **same four designs in the three languages**, written for each language by hand as a template (not translated by a tool: the idioms differ). 12 programs. Size of one: **250 to 400 lines** of program text (the template, without the driver, probes and the fakes), 8 to 12 files in Go (3 packages), 6 to 10 in Dart and Rust.

| program | shape | the layers, in order (outermost first) |
|---|---|---|
| `reqhandler` | a request handler: reads a request, validates, runs a service, stores, answers, writes an audit line | `entry` (fake network read) → `decode` (split fields) → `validate` (branches on values) → `service` (behind an interface) → `repo` (fake database) → `respond` (fake network write) and `audit` (fake file append) |
| `cfgreader` | a config / message reader that transforms | `fs` (fake file read) → `lex` (loop over characters) → `parse` (switch / match, errors) → `transform` (rename, default, merge) → `emit` (fake file write, fake network write) |
| `eventloop` | an event loop that dispatches to callbacks | `queue` (ordered fake source) → `dispatch` (table of handlers) → `middleware` (closures wrapping closures) → `handler` (state held in a struct) → `effects` (fake writes) |
| `pipeline` | a batch pipeline of generic stages with fan-out | `ingest` → `stage[T]` (generic, closure-built) → `fanout` (a slice of receivers) → `aggregate` → `store` (fake database) and `push` (fake network) |

### 1.2 What each contains

The contexts are those of G13/G14 (`call`, `closure`, `iface`, `field`, `elem`, `file`, `pkg`, `generic`, `ref`) and the **return direction** (G14). ✓ is a context the program contains **stacked** with another (not an isolated pair); Dart has no `ref`, as in G13. The same table holds for the three languages (a ✓ in `ref` is a pointer argument in Go, `&mut` in Rust).

| program | call | closure | iface | field | elem | file | pkg | generic | ref | return |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `reqhandler` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | | ✓ | ✓ |
| `cfgreader` | ✓ | | | ✓ | ✓ | ✓ | ✓ | | ✓ | ✓ |
| `eventloop` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | | | ✓ | ✓ |
| `pipeline` | ✓ | ✓ | ✓ | | ✓ | ✓ | ✓ | ✓ | | ✓ |

Every context is in at least two programs, `generic` in one (it needs the language's generics; its layer is the stage type). Syntax kinds (rows of the coverage table; each program uses 25 to 40 of its language's kinds, the list is declared in the program's table, 3.2):

| | `reqhandler` | `cfgreader` | `eventloop` | `pipeline` |
|---|---|---|---|---|
| Go | `IfStmt`, `SwitchStmt`, `TypeSwitchStmt`, `DeferStmt`, `CompositeLit`, `SelectorExpr`, `IndexExpr`, `StarExpr`, `InterfaceType`, `RangeStmt` | `ForStmt`, `SwitchStmt`, `SliceExpr`, `IndexExpr`, `BranchStmt`, `ReturnStmt` (error results), `KeyValueExpr` | `FuncLit`, `DeferStmt`, `LabeledStmt`, `CompositeLit`, `InterfaceType`, method values | `TypeSpec` with type parameters, `IndexListExpr`, `FuncLit`, `RangeStmt`, variadic `Ellipsis` |
| Dart | `IfStatement`, `SwitchExpression`, `TryStatement`, `ConditionalExpression`, `StringInterpolation`, getters, `abstract class` | `ForStatement`, `SwitchStatement`, `IndexExpression`, `CascadeExpression`, `LateVariable` | `FunctionExpression`, typedef, `AwaitExpression` (one pending future), extension method | `GenericFunction`, `ForEachParts`, `ListLiteral`, `MethodInvocation` on `call()` |
| Rust | `IfExpr`, `MatchExpr`, `?` operator, `Display`, `Drop`, struct update, `dyn Trait` | `WhileExpr`, `MatchExpr`, `Index`, `IfLet`, `From` conversion by `?` | closures `FnMut`, `Box<dyn Fn>`, `impl Drop`, `Deref` | generics with bounds, iterator `for`, closures in `Vec<Box<dyn ..>>` |

The kind names are the coverage ids' names. A kind that appears in the programs of one language only is not a goal: the programs are not a second coverage of the grammar (the rows are); they are a test of what happens when the kinds are met together.

### 1.3 Generated or written once; deterministic

- **Written once, per language, as templates** (`templates/<lang>/programs/<name>/`), in the form of the existing templates: program text with a few markers that the generator expands: `{{source "<id>"}}`, `{{sink "<id>"}}`, `{{layer "<id>"}}` (a hop marker, as in G13), `{{probe}}` (the entry probe of DESIGN.md §2.3, written by the generator as for every fixture) and `{{fakes}}`. The markers carry no program logic, so the template is the program, readable as one. The generator records the position of every marker (never typed).
- Not generated from tables: a layered program has no regular shape to generate (that is G11), and writing the structure by a table would make the table the program. What **is** a table is the claim about the flow (3.2), which is short.
- **Determinism** (DESIGN.md §2.1): no map iteration (the fake database and the fake file system are ordered slices with linear search, the dispatch table of `eventloop` is a slice of `(name, handler)`), no goroutine / isolate / thread, no `select` with several ready cases, no `Future` race (Dart `await` only of the one pending future, as the rows do), no time, no random (the fakes use a logical counter). A run is single-threaded; `eventloop` is a loop over a queue, not an event library. Loops are bounded by `k_loop_bound`. Each **scenario** (an entry function; one request, one input file, one batch) has at most `max_d` = 6 `d()` sites, so a program has several scenarios, as a service has several requests. `d()` models what the program does not decide from its data (cache hit, which handler fires).
- The program text and the generator output are committed; CI regenerates and compares (as for `fixtures/`).

## 2. Fakes

Network, file and database I/O are **in-process fakes**, plain code in the program tree, generated from one shared per-language template `templates/<lang>/programs/_fakes/` and copied into each program (no import across programs; Go: package `fakes` inside the program tree; Dart: a library in the program; Rust: a module). No real I/O, no standard-library I/O, no framework, no third-party code.

| fake | what it is | the data goes in / out by |
|---|---|---|
| network | `Conn` with an ordered inbox of frames the scenario was given and an outbox slice | `Read() frame` (a call that returns the next frame), `Write(frame)` (appends) |
| file system | an ordered slice of `(path, content)` | `Open(path)`, `ReadAll`, `Append`, `WriteFile`; a missing path is a value, not a panic |
| database | a slice of rows (an int key, fields) with linear search | `Insert`, `Get(key)`, `Update`, `Scan` in insertion order |

The fakes carry **no `source` or `sink` call**. A source is `source()` / `sourceString()` (Rust `source_string`) written where the input is produced (`{{source "r_id"}}` in `entry` or in the scenario's setup: the value goes into a frame, a file or a row, so it reaches the program **through** the fake, by a store and a load, and the fake's store/load is part of the path); a sink is `sink(v)` / `sinkString(v)` in the outbound layer, next to the fake's write (`{{sink "k_resp"}}`). So every logical sink is a **different call site**, and `file:line:col` of the token identifies it, as in all the other truth. A fake is the same code in every program of a language, so a tool sees the same library shape in each.

Implicit calls are not dropped: Go `String()` through `fmt` and `defer` in `audit`, Dart `toString()` in an interpolation, getters, `call()`, `late` initialisers, Rust `Display::fmt`, `Drop`, `Deref`, `From` through `?`. The row's `implicit_calls` list (DESIGN.md §2.3) is kept for each program, and the check stays the one-way rule of the repository: a listed kind that is not observed is allowed, an observed implicit call that no listed kind claims fails the take. Nothing is loosened.

## 3. Sources, sinks and controls

### 3.1 How the run decides which source reaches which sink

A program has **S sources** (6 to 8: `int` and `string`, the request id, a field of the body, a header, a file line, a row key) and **K sinks** (5 to 7: the response status, the response body, the audit line, a database column, a pushed message). The existing check ([DESIGN.md §4](DESIGN.md)) has one source and one sink per variant function; the program version is the same rule applied per pair:

1. The runtime gets a **source id per call site** (`rt.SourceAt(id)`, in Dart and Rust the same). In one **pass** exactly one source `i` takes the pass's value `v` of `flow_sources` (`-1, 6, -37, 1000`; a string source gets the string form defined in G10); every other source returns its own constant (`10*(k+1)`, as the other slots do). Every sink call records `(sink id, value)`.
2. For each scenario, each source `i` and each `v`, the driver walks **all decision sequences** (DESIGN.md §2.1) and records the set of traces of every sink `j`.
3. **`i` reaches `j`** in that scenario when the set of traces of `j` differs between two values of `v`. Both outcomes are decided by the run, over every `v` and every decision sequence, so a branch on the source (an implicit flow) and a value moved by assignment are found in the same way: `implicit` is the table's claim (3.2) and a flow that the run sees only through a branch is checked against it (a program with `implicit: false` whose only dependence is a branch fails the take, as `via: control` does today).
4. **Marks** (`t(n)` at `{{layer}}` and at branch heads) record which layers ran in each run. They give the evidence for `dead-branch` controls (a mark that no run records) and for the hop check below, and they let a row say which layers a flow crossed.

A pass costs one run of a scenario per decision sequence, so S × 4 values × the scenarios × (at most 2^6, usually 2^2 to 2^4) is some thousands of runs per program, in one process (the Rust take builds one crate per program).

### 3.2 The reach table and the controls

Each program has `templates/<lang>/programs/<name>/reach.json`, short (about 25 to 40 lines, the program's one hand-written claim, like a meaning table): `{"scenarios": [...], "uses": {"kinds": [...], "ctxs": [...]}, "reach": [{"scenario", "from": "<source id>", "to": "<sink id>", "reached": true|false, "implicit": false, "via": ["<layer id>", ...], "reason": "<class>"}]}`.

- A **reached** entry says which layers the flow crosses (`via`, in order; the generator turns the layer markers into `hops` with positions and the take checks that each call hop is a line of the taken calls, as the G13 hop check does).
- An **unreached control** has a `reason` of one class: `sanitised` (a branch on the value that writes the same constant on both arms, or a lookup by a fixed key: the value really does not change the sink, not "a function called `sanitize`"), `overwritten`, `other-field` (a sibling field of the same object), `wrong-instance` (a second object of the same type), `before-write` (the sink reads before the store), `dead-branch`, `other-request` (a value of one scenario that the other does not read). No class names a tool's rule.
- **The count**: per program the table has about as many controls as reached entries (12 to 16 of each). Pairs that have no path by construction and no designed reason (`unrelated`) are **checked by the run** (the sink must not change) and are counted in the program's meta line, but get **no row**, so a program of 7 sources and 6 sinks has about 28 rows, not 42 per scenario. The check goes both ways, and fails the take on either: an entry that is `reached` and the run sees no change; a pair that the run sees reach that the table does not list as `reached`. The table is never loosened to match a run: a failure is fixed in the program or the table.
- The `uses` lists are checked: Go (`go/ast`) and Dart (`analyzer`, already a dependency) kinds are found in the program source by the same listers; **Rust has no parser of the source in the harness** (its kinds come from the Reference), so the Rust `uses.kinds` is the declared list and only the contexts are checked (by their hop markers). That limit is written in the Rust program rows, not hidden.

## 4. Truth

### 4.1 Files

```
programs/<lang>/_meta.json                   toolchain, flow_sources, schema (as combos/<lang>/_meta.json)
programs/<lang>/<name>/                      the generated program: the files, the driver, the fakes, program.json
programs/<lang>/truth/<name>.flow.jsonl      one row per reach entry
programs/<lang>/truth/<name>.calls.jsonl     the calls taken from the flow runs, as for combos
templates/<lang>/programs/<name>/            the program template and reach.json
templates/<lang>/programs/_fakes/            the fakes
```

A new top-level tree: `fixtures/`, `truth/`, `perf/` and `combos/` stay byte-identical. Commands: `harness gen-programs -lang <l>` (writes the tree), `harness take-truth -lang <l> -set programs [-only <name>]`, `harness check-grammar -lang <l> -set programs`; CI runs them as one group in the `combos-<lang>` jobs.

### 4.2 The row

A flow row has the base fields (`fixture` = the program name, `func` = the scenario's entry function, `id`, `flow`, `implicit`, `type`, `source`, `sink`: positions of the `source(`/`sink(` tokens) and:

- `id`: `<scenario>--<source id>--<sink id>` (for example `req-ok--r-body--k-audit`); `[a-z0-9-]`, chosen in the table, **stable**: it never changes when the program text moves.
- `prog`: `<lang>-prog-<name>`, the same string as the coverage id and in every flow and calls row (one `grep` finds the rows of a program, as `combo` does).
- `flow`: `true` for a reached entry, `false` for a control. `reason`: the class (controls only).
- `source_id`, `sink_id`: the ids of 3.1; `hops` (reached rows): `{"edge", "site", "callee"}` per layer crossed, with the edge names of §5b / §5c (`arg-param`, `closure-call`, `dispatch`, `field-store`, `elem-load`, `ref-store`, `return-result`, ...) so that a stacked path is the concatenation of the known hops. `ctxs`: the contexts on the path, sorted.

A calls row has `prog` and the scenario; it is taken from the flow runs as in G13. No cfg truth for programs.

### 4.3 `truth-diff` and `-check-keys`

Two kinds are added in `harness/truthdiff` (task G15-TD), both optional (a tree with no `programs/` gives the same summary and digests as today): **`prog-flow`** (files `programs/*/truth/*.flow.jsonl`, key `lang`, `fixture`, `id`; verdict `flow`, `implicit`, `type`, `reason`; the positions in `hops` are `hop_sites`, so a move is `moved`) and **`prog-calls`** (the shape key of `calls`, plus `prog`). Coverage ids `<lang>-prog-<name>` are rows of `coverage`. The reason of an added row is `new-program` (as G13/G14). `-check-keys` follows the rules of `.claude/rules/truth-keys.md`: the key of a row is `(lang, fixture, id)`; renaming a source, sink or scenario id changes the meaning of a row and needs an entry in `release/key-changes.json`; editing a program so that positions move, or correcting a verdict, keeps the key (a lost key is then a bug of the PR). Because the ids are written by hand in the table, a program should be edited rarely: an edit is a table change.

### 4.4 Coverage

A section `## Programs (G15)` in COVERAGE.md and the site, written only when some language has a `programs/` tree, and a key `programs` in coverage.json (ids `<lang>-prog-<name>`, states `template` / `n/a: <reason>` / `todo`, as the cells of §5b). Per program and language: sources, sinks, **reached rows, unreached rows by reason**, calls rows, the contexts and syntax kinds it uses. An `n/a` is only for a reason the language causes (Dart has no `ref`: the `ref` column is `n/a`, not the program); a cell the harness cannot take is `todo` with its reason. The existing keys and sections do not change.

## 5. Numbers and time

### 5.1 Rows (targets, counted again by `G15-CHECK`)

| per language | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| programs | 4 | 4 | 4 | 12 |
| sources / sinks per program | 6 to 8 / 5 to 7 | same | same | |
| flow rows per program (reached + controls) | 24 to 32 | 24 to 32 | 24 to 32 | |
| **flow rows** | **about 110** | **about 110** | **about 110** | **about 330** |
| of which reached / unreached | about 55 / 55 | | | about 165 / 165 |
| calls rows (a program calls 40 to 80 functions) | about 500 | about 500 | about 600 | about 1,600 |
| files committed | about 45 | about 35 | about 35 | about 115 |

Against 11,660 + 11,216 combo flow rows these are few and each is a **path through several layers**, which the combos rows are not.

### 5.2 `take-truth` and CI time

A program is 250 to 400 lines; a G13/G14 fixture is about 750 lines with its driver, and `combos-go` takes about 90 s for 328 of them (G14 check, minus about 30 s of setup), so by lines a program costs less than a second of build and 0.5 to 1 s of runs (S × 4 values × scenarios × decision sequences, thousands of runs of a small function). Rust builds one crate per program, not one for all (debug, no dependencies): 6 to 10 s of compile each on a 4 vCPU runner. **The estimates, reasoned and not measured** (the first program task measures them), with a factor 5 to 10 of margin on the build:

| | Go | Dart | Rust |
|---|---:|---:|---:|
| `take-truth -set programs` of 4 programs | +5 s | +10 s | +30 s |
| `generate` / `check-grammar` / diff | +2 s | +2 s | +2 s |
| tests that read the tree (G14 follow-up: the `Test` group) | +1 s | +1 s | +1 s |
| the job it adds to | `combos-go` (about 2 min) | `combos-dart` (about 2.7 min) | `combos-rust` (about 3.6 min, the longest after `go`) |

The group goes into the existing `combos-<lang>` jobs (no `.github/` change, no approval), as in G14 choice A. The run is about 5 min today and the `go` job is expected at about 3.5 min after #545 and the change of 00435; the run is set by its longest job (`combos-rust` about 4 min 10 s with the programs), so **the whole run stays at about 5 to 6 min, inside the budget of 10 min**, with 4 min of margin even if the estimates are 3 times too low. No split is needed; if a measured job passes 6 min, the task puts the programs in jobs of their own (a question then). One point to do before: the G14 follow-up put "share one tree read between the truth-diff tests" first; G15 adds a tree that the same readers read (small, about 100 files), so the effect is small; it is not a G15 task, and the plan does not depend on it.

## 6. Tasks and releases

One task is one change of about 200 lines of code (the program template counts as code; tests, docs and generated files do not); a task is a stack of at most 3 pull requests. Rules kept from G14: only one task at a time changes the Go files of `harness/truth` and the packages it imports (the Rust shared hash moves and every Rust truth is retaken: one full retake, said in the PR); generated files are in disjoint trees (`programs/<lang>/`); `COVERAGE.md` and `coverage.json` are not committed.

```
Wave 0:  G15-FMT    G15-TD    G15-RUN → G15-RUN-DART → G15-RUN-RUST     (RUN serial: harness/truth)
Wave 1:  G15-GO-1  (alone: it reports effort and CI time; the next waves may be resized)
Wave 2:  G15-GO-2, GO-3, GO-4   G15-DART-1..4   G15-RUST-1..4          (after the report and the user's answer)
Wave 3:  G15-COV   G15-DOC
Wave 4:  G15-CHECK
```

| task | title | depends on | size (code) | label | notes |
|---|---|---|---:|---|---|
| G15-FMT | `feat(programs): program templates, reach table and gen-programs` | none | ~200 | none | markers, `reach.json` loader and its checks (ids, `uses`, reasons in the closed set), `check-grammar -set programs`, fakes copy. No program yet, so no tree |
| G15-TD | `feat(truthdiff): prog-flow and prog-calls kinds` | FMT (the layout) | ~120 | none | 4.3; tests: an empty tree is no change; a lost key fails and passes with an allow entry |
| G15-RUN | `feat(truth): the several-source reach check, take-truth -set programs (Go)` | FMT | ~200 | none | `harness/truth` + `harness/rt/go` (`SourceAt`, sink ids), the pass loop of 3.1, the two-way check, the hop check. Go output only |
| G15-RUN-DART | same, Dart driver | RUN | ~100 | none | `harness/rt/dart` |
| G15-RUN-RUST | same, Rust driver | RUN-DART | ~100 | none | `harness/rt/rust`: the shared hash moves, one full retake |
| G15-GO-1 | `feat(programs): Go, reqhandler (with the fakes)` | FMT, RUN, TD | ~250 | **minor** | 2 PRs: the fakes and the table; the program. **Its developer reports the effort (hours, PRs, what surprised) and the measured `take-truth` and CI times**, as the PR text and in `report`; then stop for the user |
| G15-GO-2, 3, 4 | `feat(programs): Go, cfgreader` / `eventloop` / `pipeline` | GO-1 and the report | ~250 each | **minor** | one PR each (a stack of 2 where the template passes 250) |
| G15-DART-1..4, G15-RUST-1..4 | `feat(programs): Dart, ...` / `Rust, ...` | the language's RUN, GO-1 | ~250 each | **minor** | Dart-1 and Rust-1 include that language's fakes (a stack of 2) |
| G15-COV | `feat(coverage): the programs matrix` | FMT | ~120 | none until a program exists (then rows ride in the first program's release) | 4.4 |
| G15-DOC | `docs: programs in DESIGN.md and README` | all programs | docs | none | the rule, the tree, the row |
| G15-CHECK | `docs: G15 check` | all | docs | none | DESIGN.md §10: every program has reached and unreached rows by reason; `truth-diff` shows G15 only adds; times against 5.2; counts recomputed |

Twenty tasks; three developers fit waves 0 and 2. Wave 2 is the part the first program may resize (a bigger program than 250 lines would double its tasks).

**Releases.** A PR that adds program rows is `minor`; the harness, tool, coverage-before-rows, docs and CI PRs have no label (a patch or none); never `major`. **One minor release per language**, in the order Go, Dart, Rust, merged one language at a time (as G14), so each tag holds one language's four programs; the operator merges the release PR after the language's last program. The first program (`G15-GO-1`) is merged alone and its release is held until the user has answered the report.

## 7. Questions for the user

1. **Four programs per language (`reqhandler`, `cfgreader`, `eventloop`, `pipeline`), the same four in each language?** Recommended. The alternative is three (drop `pipeline`: it is the one that needs generics and the smallest idea), which makes 9 programs and 14 tasks.
2. **Types: `int` and `string` in the programs, or `int` only (as G13/G14)?** Recommended: both, because a request, a file line and a header are strings and the run already supports the string lane (G10). It makes the reach table carry a `type` and a string pass per source.
3. **Rows: reached entries plus designed controls only (pairs with no designed reason are checked by the run but get no row), or the full source × sink matrix?** Recommended: the former (about 330 rows; the full matrix would be about 900 and mostly rows of the kind "unrelated"). Say if you want the complete matrix as the program's truth.
4. **Is the template of a program counted as code for the 200-line rule?** The plan counts it, which makes a program one 250-line task (or a stack of 2). If it is not counted, a language is 4 small tasks and the tasks above shrink.
5. **After G15-GO-1, who decides the resize?** The plan stops after it and asks you, with the developer's report of effort and CI time. Say if you prefer that the other two Go programs start in parallel with it.
6. **One minor per language (release held until the language's four programs are in), or one per program?** Recommended: per language.
7. **`eventloop` in Dart uses `await` of the one pending future (as the rows do); Go and Rust have no concurrency in the programs.** OK? A goroutine / thread version is not in the plan.

## 8. What this plan leaves out

- **G16** (the standard library: real `net/http`, `os`, `database/sql`, `dart:io`, `std::fs` as the program's I/O; and models of std functions): the fakes are in-process code, so a tool's std models are not exercised here.
- **G17** (cross-module: several go modules / pub packages / crates with a dependency graph, and string types as their own goal): `pkg` here is a package of one program, as in G13; the programs have one module each.
- The follow-ups of the context nesting (context inside context as a generator rule, a Dart mixin form of `iface`, Rust static dispatch, a `kill` control per context): the programs stack contexts by design, by hand, not by a rule that is verified for every combination.
- A tool adapter, scoring (recall / false positive per program is by the user, as in SCALE.md §5), `check-scale` hints, `.github/` changes, a change of `.github/ghmint/`, rulesets or settings.
- Any measurement that needs the code: the take time, the real rows and calls counts (`G15-GO-1` and `G15-CHECK` give them).

## 9. Corrections after G15-CHECK (2026-12-08)

The plan above is kept as written. What the check found different from it (the numbers are in DESIGN.md §10, "G15 check"):

- 4.3 and 4.4: the coverage cells `<lang>-prog-<name>` are in `coverage.json` but are not rows of the `coverage` kind of `truth-diff` (they have no `kind`), so the report shows no coverage change for the programs. (Fixed afterwards: `rowsOfJSON` reads them, by their `program` field.)
- 1.1: two programs are above 400 lines of source (Dart `eventloop` 440, Rust `cfgreader` 413); a program has 6 to 9 files, not 8 to 12 in Go.
- 1.2: the syntax kinds per program are 8 to 13 declared in `uses.kinds`, not 25 to 40.
- 3.1: 11 reached rows are inside one function (`via: []`): the hop check has nothing to check for them.
- 5.1: the rows are 348 flow (173 reached, 175 controls) and 1,505 calls; the files in `programs/<lang>/` are 54, 55 and 54, because the plan did not count the fakes, `program.json`, the truth and `_meta.json`.
- 5.2: the programs add 5 s (Go), 14 s (Rust) and **84 s (Dart)** to the combos jobs; the Dart estimate (+12 s) was 7 times too low, because `gen-programs` and `check-grammar` each start the analyzer for `uses.kinds`. The run is 4 min 34 s to 5 min 3 s.
