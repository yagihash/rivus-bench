# G13 plan: syntax × context combinations (the syntax of each row written inside functions, files and packages)

Status: a plan, docs only. No template, fixture, truth, harness, CI or DESIGN.md change. It decides what G13 builds, shows the counts and the time it would take, records the user's answers to the questions of the first version (section 9) and splits the work into tasks (section 8). The operator shows it to the user; no G13 task is queued until the user approves it.

**Revised on 2026-12-07 after the user's review of the first version (the answers are in section 9).** What changed: (1) the syntax of the row now sits **inside** the context (the body is the body of the called function, of the closure or of the method), no longer behind a pass-through carrier (2.1, 2.2, 3.2); (2) a ninth context `ref` (Go pointer argument, Rust `&mut` argument; `n/a` in Dart) is added; (3) the ids of the rows carry `<lang>-<fixture>@<ctx>` in a field (4.2). Numbers that changed because of that are marked **(changed)**; the release cut and the CI split were expected not to change, but the row count did (the `ref` context adds rows), and the table below says exactly what moved.

| | first version | this version |
|---|---|---|
| contexts | 8 | 9 (Dart: 8 and one `n/a`) |
| flow rows, Go / Dart / Rust / all | 2,856 / 3,920 / 4,024 / 10,800 | **3,213 / 3,920 / 4,527 / 11,660** (+860: only the `ref` context of Go and Rust) |
| fixtures | 617 | 617 (no change) |
| the release cut | one minor per language | one minor per language (no change; the Go and Rust releases have 9 contexts) |
| the CI split | `combos-<lang>` jobs, whole run about 4 min 5 s | the same split, whole run about 4 min 5 s; no-split whole run about 6 min 50 s (no change in the estimates that decide) |
| `take-truth` Go / Dart / Rust | 49 s / 174 s / 80 to 130 s | **53 s** / 174 s / **84 to 135 s** |

Sources, as read when this was written (main at `1eb8fb45`, 2026-12-07):

- `docs/DESIGN.md` §2 (marks, calls), §3 (truth format, "Row keys"), §4 (meaning tables, the check by running), §5, §5a (truth-diff, version rule), §6 (CI, Rust shared input hash), §7.1 (scale generators and their packages form), "G10 check" and "G12 check" (item 6: the release body size, held for G13); `docs/G10-PLAN.md`, `docs/G11-PLAN.md`, `docs/G12-PLAN.md` (shape of this document); `docs/CI-TIME.md`.
- The committed truth and tables of main, counted with a throwaway script (not committed): `truth/<lang>/*.flow.jsonl` for the flow rows, `harness coverage -o <dir>` (`coverage.json`) for the rows of the table, `templates/<lang>/meaning/*.json` for the `via` words.
- Timings: CI run 47769108039 (push of `1eb8fb45`, `gh run view --json jobs`), the G10 and G11 runs of `docs/CI-TIME.md`, and two local `take-truth -only` runs on this Mac (below). The step logs of CI cannot be read from the sandbox, so a step time is a job time minus its known parts.
- The follow-ups held over from the G10 review (0-5) were read from the review texts of PRs #357 and #374 (`gh api .../pulls/<n>/reviews`); the operator's follow-up list is not in the repository.
- goals.md is not in the repository; "conditions 0 to 4" are read as the task text lists them (0-1 to 0-8 and the closing task).

## 0. Summary of the decisions

| point | decision |
|---|---|
| contexts | **9**: `call` (argument and return value), `closure` (capture), `iface` (method of an interface / abstract class / trait), `field` (store and load), `elem` (element of a collection), `file` (another file), `pkg` (another package: Go package, Dart library, Rust crate), `generic` (generic function), `ref` (a value written out through a pointer argument or `&mut`; the user's addition). `ref` is `n/a: no references` for Dart |
| what a combination is | one **representative flow** of a base row with value-flow truth, written **inside** a context: the row's body is the body of the function / method / closure of the context, its `source()` becomes the parameter (or the captured variable), and **the sink stays inside the body**; the caller only calls with `source()`. For `field`, `elem` and `ref` the source is stored and loaded back and then handed to the body (2.1) |
| 0-1 the choice | **mechanical, by one rule**: per base row with flow truth, the first positive `int` flow of the meaning table that is explicit, and the first one that is implicit; plus the row's `ctrl-1`; each × all applicable contexts. Recorded once in a generated, committed `combos/<lang>/reps.json`; a check recomputes the rule and fails on a row without an entry or an entry that does not exist. **11,660 flow rows (changed)** (Go 3,213, Dart 3,920, Rust 4,527) in 617 fixtures. The full products are 9,645 to 18,168 rows; section 1 |
| 0-2 shape | a new top-level tree `combos/<lang>/` (fixtures, truth, `reps.json`, `_meta.json`), **outside** `fixtures/`, `truth/` and `perf/`, so nothing existing changes. One fixture per base row (not per pair), all contexts in it. No nesting for now: decided after the G13 numbers are in; section 2 |
| 0-3 truth | today's mechanism is enough for flow (marks, meaning tables, check by running); two additions, both taken by running: the **calls truth is taken from the flow-check runs**, and each flow row has **`ctx`, `combo` and `hops`**. The edges are now the call into the function holding the body, the capture, the dispatch, the store and the load, not a pass-through. No cfg truth for combos; section 3 |
| 0-4 coverage | a section "Contexts (G13)" in COVERAGE.md and the site, a key `combos` in coverage.json (ids `<lang>-<fixture>@<ctx>`), and the same string in the field `combo` of **every flow and calls row** (greppable for rivus, 4.2); the existing rows do not change. truth-diff gets the kinds `combo-flow`, `combo-calls` |
| 0-5 follow-ups | none of `{PARSE}` (#357), per-type bodies (#374) and the capitalised type name (#374) is needed as decided (int only); the capitalised name comes with strings (follow-up G13-STR); section 5 |
| 0-6 numbers | **take-truth +53 s (Go), +174 s (Dart), +84 to 135 s (Rust) (changed for Go and Rust)**. In today's jobs the whole CI would be about **6 min 50 s** (Dart job about 6 min 10 s): over the 6 minute budget. With the combos in jobs of their own that run in parallel (approved by the user) the whole CI is about **4 min 5 s**; section 6 |
| 0-7 releases | **one minor release per language** (Go, then Dart, then Rust). A PR that adds combo truth gets `minor`; the harness, tool and CI PRs get none; never `major`. The release body keeps its summary-only form, and a test of the task G13-TD fails when a synthetic G13 report is longer than 20,000 characters; section 7 |
| 0-8 tasks | 15 tasks in 6 waves, no stack; three tasks change `harness/truth` and run one at a time; one task changes `.github/workflows/` (approval, given in principle by the user); the last is "G13 check"; section 8 |

## 1. 0-1: Which combinations

### 1.1 The full product, counted

Counted on main: the rows of the table are `harness coverage` rows (grammar plus trap), the flow figures are the committed `truth/<lang>/*.flow.jsonl` (a `flow:true` line is a positive variant, `type` absent is `int`).

| | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| rows of the table (grammar + trap, every state) | 232 | 309 | 565 | 1,106 |
| rows with value-flow truth | 166 | 215 (214 have a positive `int` flow) | 237 | 618 |
| positive flows, `int` | 308 | 462 | 497 | 1,267 |
| positive flows, `string` | 225 | 279 | 330 | 834 |
| of the positive `int` flows: implicit | 72 | 145 | 87 | 304 |
| controls (`flow:false`, both types) | 311 | 396 | 432 | 1,139 |

The products with the contexts that apply (9 for Go and Rust, 8 for Dart: its `ref` cells are `n/a` and have no row):

| product | Go (×9) | Dart (×8) | Rust (×9) | all |
|---|---:|---:|---:|---:|
| (a) every row of the table × contexts | 2,088 | 2,472 | 5,085 | 9,645 |
| (b) every row with flow truth × contexts | 1,494 | 1,720 | 2,133 | 5,347 |
| (c) every positive `int` flow × contexts | 2,772 | 3,696 | 4,473 | 10,941 |
| (c') every positive flow, `int` and `string` × contexts | 4,797 | 5,928 | 7,443 | 18,168 |

(c) with its controls = (c) + one control `ctrl-1` per row with a positive `int` flow (166, 214 and 237 rows) × contexts: 1,494 + 1,712 + 2,133 = 5,339 control variants, so 10,941 + 5,339 = **16,280** (Go 4,266, Dart 5,408, Rust 6,606).

(a) is not a candidate: a row without flow truth (`n/a`, `no-value`, `same-path`: 66, 94 and 328 rows) has no source to put into a context. (c') doubles (c) with a type axis that is not the question of G13 (`int` only, the user's answer 3).

### 1.2 The decision: one representative per kind of path, by a rule

**Why not (c).** The point of a context is *what surrounds the syntax*: the same row body run in a function of another package, in a closure, in a method. The other flows of a base row (the second operand, the `else` branch, the receiver) are already in the base truth, and they all start with the source in some slot. Carrying every one of them through 9 contexts repeats the surroundings for no new information. Two paths do differ for a context: an explicit flow and an implicit one (control dependence: the source decides a branch that is now inside a callee or a closure, which a tool treats differently from a value moved by assignment). Both are kept. (c) with its controls is 16,280 variants (1.1), 40% more than the chosen set (11,660), for the same surroundings.

**The rule** (code in `harness/combos`, task G13-CORE; it reads only the committed meaning tables and truth):

1. For each base row with flow truth: `E` is the first flow of its meaning entry, **in the table's order**, with `type` `int`, `flow: true` and `implicit: false`; `I` the first with `implicit: true`. A row has an `E`, an `I` or both (Dart: 13 rows have only `I`).
2. `C` is the row's `ctrl-1` (its first control of type `int`). A row without one is a generator error (none today).
3. The representatives of a row are `E`, `I` and `C`. Each is placed in each applicable context: `<flow id>--<ctx>` (`if-then--closure`, `ctrl-1--pkg`).
4. **Stability.** The result of the rule is written once to `combos/<lang>/reps.json` (generated, committed, never edited by hand): `{"fixture": {"E": "<flow id>", "I": "<flow id>", "C": "ctrl-1"}}`. The generator and `check-grammar` apply the rule **only to a row that has no entry**: the entry of a row that has one is never recomputed, so a flow added to a base row later cannot change an existing combination or its key (the ID rule of G12). The checks: every row with flow truth has an entry, every entry's flow ids exist in the base truth with the same `type` and `implicit`, and an entry is removed only with its row.
5. **Applicable contexts** are a table of contexts per language, not per row: `ref` is `n/a` for Dart with the reason "Dart has no pointer or reference argument: a callee cannot write into a caller's variable; an object field is the `field` context". Every other context applies to every representative (below).

This is mechanical (a program applies it, a check enforces it), uses no judgement per case, and is the same for the three languages.

**The counts it gives:**

| | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| base rows with an `E` | 153 | 201 | 213 | 567 |
| base rows with an `I` | 38 | 75 | 53 | 166 |
| representatives `E` + `I` | 191 | 276 | 266 | 733 |
| controls `C` (rows with a positive `int` flow) | 166 | 214 | 237 | 617 |
| fixtures (one per such row) | 166 | 214 | 237 | 617 |
| contexts that apply | 9 | 8 | 9 | |
| flow rows per context (`E` + `I` + `C`) | 357 | 490 | 503 | |
| **positive rows** (`E` + `I`) × contexts | **1,719** | **2,208** | **2,394** | **6,321** |
| **control rows** `C` × contexts | **1,494** | **1,712** | **2,133** | **5,339** |
| **flow rows in all** | **3,213** | **3,920** | **4,527** | **11,660** |

Per language and context: Go 357, Dart 490, Rust 503 flow rows; the count is the same for every context of a language, because every representative fits every context. The coverage table has 9 cells per base row for Go and Rust and 9 for Dart with one `n/a` (166 × 9 + 214 × 9 + 237 × 9 = 5,553 cells; 214 of them `n/a` for Dart's `ref`).

**Does every representative fit every context?** The body is moved as it is: the generator takes the meaning entry's body lines and puts them in the function, closure or method of the context; the slot that held `source()` becomes the parameter (or the captured variable, or the loaded value), and the other slots keep their constants. Every slot of a meaning entry is already an expression (the generator writes `source()` there), so a parameter can stand there. What changes is where the body runs, not what it computes: `source()` is constant inside one pass of the check, so the sink sees the same value as in the base row, and the check by running confirms it per row. The cases to watch are bodies that use a name of the enclosing function (a local helper declared in the variant, a `defer` that must belong to the function that holds it: it stays in the function of the context, which is the point), a body that assigns to the parameter (Go/Dart/Rust allow it on a copy; the generator copies the parameter to a local with the slot's old name when the body assigns to it), and a `return` in the body (the context's function returns nothing: the body's `return` is a bare return, as the variant function's is). If a pair fails the check, the task fixes the generator rule, never the truth; if no rule works for a row, the pair becomes an `n/a` row of the coverage table with a reason in `templates/<lang>/combos/na.json` (reviewed like a template; a reason of "hard" is refused as everywhere). The plan expects none, and G13-CHECK counts them.

## 2. 0-2: The fixture shape per context

### 2.1 What a combination looks like

A base variant today (Go, `IfStmt` `if-then`; the Dart and Rust forms have the same shape):

```go
func flow_if_then() {
	x := source()
	if rt.D() { x = 20 }
	sink(x)
}
```

The user's rule is that the **syntax of the row is inside the context**, and the **sink stays inside the body**; the caller only calls the context with `source()`. So the context's code is different in each row, because the row's body is in it, and a tool is tested on the combination of the two, not on a pass-through that it can learn once. The nine shapes, in Go, for the body `x := src; if rt.D() { x = 20 }; sink(x)` (`src` is where the slot's `source()` was). Each variant function is probed as today, and has at most 3 `d()` as today:

```go
// call: the body is the body of the function; the caller calls it with source()
func flow_if_then__call() { s := source(); ctxCall(s) }          // one call per line (DESIGN.md §2.3)
func ctxCall(src int)     { x := src; if rt.D() { x = 20 }; sink(x) }

// generic: the same, a generic function; the parameter is bound back to the concrete type at entry
func flow_if_then__generic() { s := source(); ctxGen(s) }
func ctxGen[T ~int](p T)     { src := int(p); x := src; if rt.D() { x = 20 }; sink(x) }

// file / pkg: the same function, in carrier.go (same package) or in package carrier (carrier/carrier.go)
func flow_if_then__file() { s := source(); ctxFile(s) }          // ctxFile is in carrier.go
func flow_if_then__pkg()  { s := source(); carrier.Ctx(s) }      // carrier/carrier.go

// closure: the body is the closure; it captures the source
func flow_if_then__closure() {
	s := source()
	cl := func() { x := s; if rt.D() { x = 20 }; sink(x) }
	cl()
}

// iface: the body is the method of the implementation; the call is through the interface type
type ctxRunner interface{ Run(src int) }
type ctxImpl struct{}
func (ctxImpl) Run(src int) { x := src; if rt.D() { x = 20 }; sink(x) }
func flow_if_then__iface() { s := source(); var r ctxRunner = ctxImpl{}; r.Run(s) }

// field / elem: the source is stored and loaded back, then handed to the body (which stays in the variant)
func flow_if_then__field() { s := source(); var b ctxBox; b.f = s; src := b.f; x := src; if rt.D() { x = 20 }; sink(x) }
func flow_if_then__elem()  { s := source(); e := []int{s}; src := e[0];  x := src; if rt.D() { x = 20 }; sink(x) }

// ref: the callee writes the source through a pointer argument; the caller reads it back and hands it to the body
func ctxStore(p *int, v int) { *p = v }
func flow_if_then__ref() { s := source(); var slot int; ctxStore(&slot, s); src := slot; x := src; if rt.D() { x = 20 }; sink(x) }
```

(The code is shown on one line for the sketch; the generated text keeps the Go rule of at most one call per line and every `rt.T`/`rt.D()` on a line of its own where the base row does.)

The flow row: `source` is the position of `source(` in the caller (`s := source()`), `sink` is the position of the sink **inside the body**, in the function, closure or method, in the other file or package for `file` and `pkg` (a path in front of it, as in the callee ids). `hops` are the edges between them (3.2). The control `ctrl-1--<ctx>` is the base control in the same context: the source goes into the slot that the sink does not read.

The check by running is the base one (DESIGN.md §4): for each of the 11,660 rows, the sink changes with the source's value (positives) or does not (controls), and `take-truth` fails otherwise.

### 2.2 The nine contexts, per language

The shapes are short templates per language and context (`templates/<lang>/combos/<ctx>.tmpl`); the generator adds the shared declarations once per fixture. `{TYPE}` is `int`. In each cell, "BODY" is the row's body lines with the slot's `source()` replaced by the parameter, `src` below.

| ctx | Go | Dart | Rust |
|---|---|---|---|
| `call` | `func ctxCall(src int) { BODY }` / `ctxCall(s)` | `void ctxCall(int src) { BODY }` / `ctxCall(s);` | `fn ctx_call(src: i32) { BODY }` / `ctx_call(s);` |
| `generic` | `func ctxGen[T ~int](p T) { src := int(p); BODY }` | `void ctxGen<T extends int>(T p) { final int src = p; BODY }` | `fn ctx_gen<T: Into<i32>>(p: T) { let src: i32 = p.into(); BODY }` (`Into::into` is a std call from the fixture: not an edge, not in the truth) |
| `file` | the function of `call` in `carrier.go`, same package | the function of `call` in a `part` file of the same library (`part 'carrier.part.dart';`) | the function of `call` in a module of a second file (`#[path = "carrier.rs"] mod carrier_file;`, relative to `fixture.rs`) |
| `pkg` | the function of `call` in package `carrier` (`carrier/carrier.go`), imported; the package gets `sink` and `rt.D()` through `rt` (it declares `func sink(v int)` over `rt.Sink`) | the function of `call` in a library `carrier/carrier.dart` (relative import; it imports `package:rivus_bench_rt` as `fixture.dart` does and declares `sink`) | the function of `call` in the library crate `ext/` (the fixture brings it with its `Cargo.toml` and `src/lib.rs`: `rustCrateDirs` has `ext` today); the crate reaches the runtime as the plan of G13-TRUTH-RUST decides (below) |
| `closure` | `cl := func() { BODY }` with `src` = the captured `s`; `cl()` | `final cl = () { BODY };` / `cl();` | `let cl = \|\| { BODY };` / `cl();` |
| `iface` | `type ctxRunner interface{ Run(int) }`, `ctxImpl.Run(src int) { BODY }`; `var r ctxRunner = ctxImpl{}; r.Run(s)` | `abstract class CtxRunner { void run(int src); }`, `class CtxImpl implements CtxRunner { void run(int src) { BODY } }` (a mixin form is the same: the abstract class is the checked case); `final CtxRunner r = CtxImpl(); r.run(s);` | `trait CtxRunner { fn run(&self, src: i32); }`, `impl CtxRunner for CtxImpl { fn run(&self, src: i32) { BODY } }`; `let r: &dyn CtxRunner = &CtxImpl; r.run(s);` |
| `field` | `b.f = s; src := b.f; BODY` | `final b = CtxBox(); b.f = s; final src = b.f; BODY` | `let mut b = CtxBox { f: 0 }; b.f = s; let src = b.f; BODY` |
| `elem` | `e := []int{s}; src := e[0]; BODY` | `final e = <int>[s]; final src = e[0]; BODY` | `let e = [s]; let src = e[0]; BODY` (an array, not `vec!`: a std macro's own calls would enter the truth) |
| `ref` | `func ctxStore(p *int, v int) { *p = v }`; `var slot int; ctxStore(&slot, s); src := slot; BODY` | `n/a: Dart has no pointer or reference argument` | `fn ctx_store(p: &mut i32, v: i32) { *p = v; }`; `let mut slot = 0; ctx_store(&mut slot, s); let src = slot; BODY` |

Notes:

- **Probes.** Every function, method and closure of a context is probed like any function of a fixture (DESIGN.md §2.3): the callee ids are `<file>:<line>:<col> <name>` with the path of the file, so a function in another file or package has its path in the id (`carrier/carrier.go:5:6 Ctx`), as the Go `dep/dep.go` ids already do. What is **not** there today: the Dart and Rust wrapping of a file other than `fixture.dart` / `fixture.rs` (Go's wrap already takes the files of a package). That is part of G13-TRUTH-DART and G13-TRUTH-RUST. The first task of each language says in its PR whether the existing mechanism (Go `//file:`, Rust `ext`) works as the sketch says; if not, it asks.
- **Reaching `sink` and `d()` from another package.** Today `source()` and `sink(v)` are defined by the driver of the fixture (DESIGN.md §4). A function in another package cannot call them in Go (`main` is not importable), in Dart (they are in the driver) or in Rust (the second crate has no `rt`). Go and Dart: the other package declares its own two-line `sink` over the runtime (`rt.Sink`, `rt.D`); that is the same runtime, so the traces are the same. **Rust is the open point**: `rt.rs` is a module of each fixture's crate (`#[path]`), and its thread-local state would be duplicated if `ext` included it too. The options are a function pointer for the sink and the probe passed into the other crate, or the runtime as a library crate that both depend on; G13-TRUTH-RUST decides and says so in its PR (the second changes `harness/rt/rust`, which the shared hash covers and the task already moves); if neither works for `pkg`, it ends with a question, not with `pkg` dropped.

  **Decided (G13-TRUTH-RUST): the runtime as a library crate.** `harness/rt/rust` is already the crate `rivus-bench-rt` (`pub mod rt;`), so a fixture with `ext/` lists it as a path dependency of the fixture and of `ext`, and the take-time copy of `main.rs` says `pub use rivus_bench_rt::rt;` in place of `#[path] mod rt;` (`crate::rt::..` in the fixture still resolves). One crate means one `thread_local!` state; `ext` writes `use rivus_bench_rt::rt::{d, p, sink};` and its functions look like the fixture's. A function pointer would have changed the shape of every body in `ext`. The driver learns the other files through `rt::driver_flows_in` (a frame in `carrier.rs` or `ext/src/lib.rs` is a fixture frame; the call's `file` is that path).
- **The Rust second crate.** Rust truth is taken with direct `rustc` calls, one fixture at a time (DESIGN.md §2.6, §6). `ext` is already a crate of a fixture there (used for `macro_rules!` of another crate), so `pkg` needs no new kind of build; the fixture's `.inputs` hash covers its files. `file` is a module of the same crate, so nothing is added to the rustc line.
- **Dart: what "another package" is.** The task names the Dart library; a fixture directory of `combos/dart` is one package (`pubspec.yaml`, as `fixtures/dart/pubspec.yaml`), so `file` is a `part` of the fixture's library and `pkg` is a second library (own namespace and privacy) in a subdirectory.
- **`generic`.** The body is written in the concrete type, as in the base row: the generic function binds its parameter back to `int` at the entry (Go `int(p)` with a `~int` constraint, Dart `final int src = p`, Rust `p.into()`), so the base body is not rewritten with `T`. The call site instantiates `T` with `int`, and the edge `generic-bind` records it (3.2).
- **`iface`.** The dispatch is through the interface type (a variable of the interface type holding the one implementation the program names), so which method runs is fixed and the call is a dispatch for a tool. Go interface, Dart abstract class (a mixin is the same shape and not added: it would be a tenth context for the same dispatch), Rust trait object.
- **Determinism.** No context has concurrency, a map or a `Future`; the `d()` of the representative is unchanged. No `fresh_process` row.

### 2.3 Where the files go, and "G13 only adds"

```
combos/<lang>/_meta.json         toolchain, lang_version, flow_sources, contexts, schema (as truth/<lang>/_meta.json)
combos/<lang>/reps.json          the representatives (section 1.2), generated
combos/<lang>/fixtures/<id>/     the fixture of base row <id>: fixture.<ext>, main.<ext>, and the files of file/pkg
combos/<lang>/truth/<id>.flow.jsonl
combos/<lang>/truth/<id>.calls.jsonl
templates/<lang>/combos/*.tmpl   the context shapes (new files; no existing template is read differently)
templates/<lang>/combos/na.json  the n/a cells with reasons (Dart `ref`)
```

`<id>` is the id of the base fixture (`ifstmt--basic`); the files of one language are generated by `harness gen-combos -lang <lang>` and taken by `take-truth` with a set flag (G13-CORE and G13-TRUTH-*). Reasons for a tree of its own, not `fixtures/<lang>` and `truth/<lang>` (the user's answer 7: yes):

- **Nothing existing can change.** `harness generate` and `take-truth` treat a stray entry of `fixtures/` and `truth/` as an error and remove files of a fixture that is gone; the CI jobs diff both trees; the G12 `truth-diff` reads them as the six old kinds. A new tree needs a new kind in `truth-diff` (G13-TD), which is the honest signal: the combos are rows nobody had.
- **It follows `perf/`** (G11), which is also generated, committed and outside both trees, with its own `meta.json` and a CI step.
- The base fixture of a row is **not** read or copied: a combo fixture has its own copy of the row's body (the generator renders the row's meaning entry again, inside the context), so a change to `fixtures/` shows in `combos/` only through the generator, as a diff.

**Existing rows do not change.** No file of `fixtures/`, `truth/`, `perf/`, `grammar/`, `templates/<lang>/rows` or `meaning` is edited by any G13 task. G13-CHECK shows it: `truth-diff` from the last tag before G13 to main reports only `added` rows of the new kinds and no `moved`, `verdict` or `fields` change of an old kind. If a task finds that an old row must change, it ends with a question.

### 2.4 Do contexts nest?

**Not in G13; decided after the G13 numbers are in** (the user's answer 6). A nested pair (a field inside a closure) is 9 × 9 ordered pairs, and there is no mechanical rule that picks fewer without a human choice of which pairs matter; the nested count at the chosen rule would be about 8 times the 11,660 rows. The plan keeps the context names stable and does nothing else for it; G13-CHECK records the measured times so that the decision can be made on them.

## 3. 0-3: The truth

### 3.1 Is today's mechanism enough?

- **Marks and `d()`** (control flow): the row's `d()` and loops are unchanged and now run inside the function of the context; the contexts make no mark and no decision of their own. **No cfg truth is taken for combos.** Reason: a context changes where the row's syntax runs, not which paths it has; the row's own cfg is in `truth/<lang>/` and is the same code. (A cfg line of the context function would be the base row's line again, one per row and context: 11,660 copies of known truth. If a user needs the cfg of a body inside a callee, the variant function's `scope: func` lines are what `take-truth` would write; it is listed as not done in section 10.)
- **Value flow**: the meaning tables and the check by running (DESIGN.md §4) are enough as they are. The rep's flow row comes from the base row's entry (`flow`, `implicit`, `type`, `id`), the position of the source and of the sink from the generated text, and `take-truth` runs each variant for every source value of `_meta.json`'s `flow_sources` with all decision sequences, and fails on an unobservable positive or a control that changes. Nothing new is written by hand: the contexts are templates, the rule of section 1 is a program, and the only table a person writes is the short one of 3.2 (which edges a context has).
- **Calls**: **not enough as it is, one addition.** Today the calls truth is the calls of `fixture()` (the template part); the variants are run only by the flow check, which keeps their sink values and no calls ("Only the template part of a fixture is read, not its value-flow variants (the run never calls them)", DESIGN.md §3). A combination's edges (`ctxCall(s)` called from the variant, the closure call, the dispatch) and the calls inside its body are therefore in no truth. G13-TRUTH-* make the flow runs log the calls as `fixture()` runs do (the same probe and call log; the driver's `--flows` mode keeps the log, per variant) and write the union, over variants, source values and decision sequences, to `combos/<lang>/truth/<id>.calls.jsonl`. It is a function of the runs, not a text written by hand, and it uses the unchanged machinery for sites (Go's real columns restored from the AST, Dart/Rust stack frames) and for `implicit`/`kind`/`via`.

### 3.2 The edges a context adds, and how they are written

The flow row has three new fields (a new field in the row format: counted once per kind by `truth-diff`, as the G10 `type` was):

- `ctx`: the context's name.
- `combo`: `<lang>-<fixture>@<ctx>`, the same string as the coverage id of the cell (4.2).
- `hops`: the edges between the source and the sink in the order the value takes them, each `{"edge", "site", "callee"}` (`callee` only on a call edge). `site` is a `file:line:col` of the committed combo fixture (with the file's path for `file`/`pkg`).

The edge names, now that the body is **inside** the function, closure or method (this is the one table a person writes: which markers a context template has; positions are never typed, the generator records the position where it wrote each marker, as it does for `source()` and `sink()`):

| ctx | hops (in order) | what they are | the edge in the calls truth |
|---|---|---|---|
| `call`, `file`, `pkg` | `arg-param` | the argument at the call (`ctxCall(s)`) and the parameter it binds (`src` in the signature); the body's use of `src` is the start of the body's own flows, which the base truth already has | the call: `site` = the call in the variant, `callee` = the function holding the body (`<pos> ctxCall`; for `file` and `pkg` the callee id has the path) |
| `generic` | `arg-param`, `generic-bind` | as `call`, then the binding of the type parameter back to the concrete type at the entry (`int(p)`, `final int src = p`, `p.into()`) | the call of the generic function (Rust names are normalised without the type arguments, as the Rust probe names already are) |
| `iface` | `arg-param`, `dispatch` | the argument and the parameter of the method; `dispatch` is the call through the interface type (the static receiver is the interface, the callee is the implementation) | the call: the callee is the **implementing method** the run observed (`<pos> CtxImpl.Run`), explicit, no `via` |
| `closure` | `capture`, `closure-call` | the use of the captured variable inside the literal (the body's `src` is `s` itself) and the call of the closure value | the call of the closure: `callee` = `<pos> func-lit`, explicit |
| `field` | `field-store`, `field-load` | the assignment `b.f = s` and the read `b.f` | none (no call) |
| `elem` | `elem-store`, `elem-load` | the literal `[]int{s}` and the index `e[0]` | none (no call; no std call: the Rust form is an array, so no macro's calls enter the truth) |
| `ref` | `arg-param`, `ref-store`, `ref-load` | the argument of the store function, the write through the pointer in the callee (`*p = v`, positions of the `*p`), and the caller's read of the variable | the call of the store function (`<pos> ctxStore`), explicit |

**What the check by running does with hops.** (1) The flow check proves the *whole* path: the sink changes with the source (positives) or does not (controls). (2) A new check in `take-truth`, for the contexts that have a call edge, requires that the `(site, callee)` of every `arg-param`, `dispatch` and `closure-call` hop is a line of the taken `combos/<lang>/truth/<id>.calls.jsonl`; a hop that the run did not see fails the take. (3) `field`, `elem` and the store/load of `ref` have no call to observe at the store and the load; their hops are checked by the flow check only, and by the control `ctrl-1--<ctx>`, which carries the source through the same context to an unused slot, so a tool that treats the container as tainted for all uses is told apart. (A control that *kills* the value inside the context is not made: it would add `rep × contexts` more rows, 6,321, for one more fact; listed in section 10.)

**Calls truth: `via`, `via_entry`, `via_syntax` and implicit calls.**

- The edges of a context have no `via`: the caller is a function of the fixture (an explicit call). A `via`/`via_entry`/`via_syntax` row exists in the combos exactly where the **representative's own code** has it (a `std-callback` trap such as `slices.SortFunc`, a Dart interpolation `tostring`), and it is taken by the same rule as today: from the call site, statically, never from the runtime's frames. The body is the base body, so it is the same rows, now with `site` inside the function of the context.
- **Implicit calls** (`defer`, `go`, `range-func`, `getter`, `operator`, Rust `Drop`/`Deref`, ...) of the representative are observed by the same probes, so each appears in the combo's calls truth with its `kind`, `site` and `stmt`; the table row's `implicit_calls` check (both ways, DESIGN.md §2.3) applies to the representative's kinds. **Nothing is dropped**: a representative that has an implicit call has it in all its contexts. A `defer` in a body belongs now to the context's function, not to the variant, which is the point of the combination.
- The flow rows' `implicit` field is the base row's; a representative that is implicit stays implicit in each context.
- Each calls row has `ctx` and `combo` too (the context of the variant that holds its site; a site is in exactly one variant).
- Nothing is tailored to a tool: a context is a language construct (the table above), the rule is blind to which tools exist.

## 4. 0-4: The coverage table, the row format and the G12 keys

### 4.1 COVERAGE.md, coverage.json, the site

- **COVERAGE.md** gets a section "Contexts (G13)" after the row table: for each language a matrix, one row per base row with flow truth, one column per context, a cell `template`, `n/a: <reason>` (or `todo` while a language is unfinished); the summary line counts the cells per state; the counts of section 1 are in it (reps, flow rows, calls rows). The existing table and its summary line are not touched.
- **coverage.json** keeps `categories` as it is and gets one new top-level key `combos`: per language `{"contexts": [...], "rows": [{"id", "kind", "variant", "fixture", "ctx", "state", "reason", "reps", "flow_rows", "calls_rows"}], "counts": {...}}`. The `id` of a cell is `<lang>-<fixture>@<ctx>` (`go-ifstmt--basic@closure`): the `@` cannot occur in a fixture id (`[a-z0-9-]`), so it never collides with the id of an existing row. The badges and the site read `categories` only and are unchanged; the site gets one more panel per language (the matrix, filterable by context). The harness change is `harness/coverage` and the site template: G13-COV.
- The state of a cell is computed, not written: `template` when the fixture exists and its truth is committed, `n/a` when `templates/<lang>/combos/na.json` has a reason for it (Dart's `ref`: 214 cells), `todo` otherwise; `check-grammar --no-todo` fails on a `todo` cell once a language is released.

### 4.2 The G12 row keys, and the greppable id

**Where rivus finds "construct × context" (the user's note).** rivus removes a regression case only when a bench row covers the same shape with the same verdict, so a row's construct and context must be one greppable string. It is `combo`: `<lang>-<fixture>@<ctx>`, **a field of every flow row and every calls row** of `combos/` (`"combo":"go-ifstmt--basic@closure"`), the same string as the id of the coverage cell. `grep '"combo":"go-ifstmt--basic@closure"' combos/go/truth/*.jsonl` gives all rows of one construct in one context (flow and calls); `grep '@closure'` gives a context. The same two parts are in the key (`fixture` is the construct, the flow `id` ends in `--<ctx>`), so a user of the key needs no new field; `combo` is there to be searched. It is derived (from `lang`, `fixture` and `ctx`), so `truth-diff` does not compare it as a field of its own (it is in the key).

The G12 rule (DESIGN.md §3 "Row keys"; `.claude/rules/truth-keys.md`) is that a key does not change unless its meaning does. The combos are **new kinds of row**, so they have keys of their own and no old key is touched:

| kind | row | key | position in the key? | compared fields |
|---|---|---|---|---|
| `combo-flow` | one flow of a combo fixture | `lang`, `fixture`, `id` (`<flow id>--<ctx>`) | no | `flow`, `implicit`, `type`, `sink_type`, `func`, `source`, `sink`, `ctx`, `hops` (the positions in the hops are position fields: a change only of them is `moved`) |
| `combo-calls` | one call of a combo fixture | the **shape** `(lang, fixture, callee name, implicit, kind, via, via_entry, via_syntax)` and the rank by position, as `calls` | exact key yes | as `calls`, and `ctx` |
| coverage | one cell | `id` = `<lang>-<fixture>@<ctx>` | no | `state`, `reason`, `reps`, `flow_rows`, `calls_rows` |

What makes them stable: the fixture id is the base row's (G12: stable), the context names are a closed list, the representative's flow id comes from `reps.json` (never recomputed, section 1.2). A base row that is renamed or split by a later key change (an entry of `release/key-changes.json`) would need the same entry for its combos; G13-TD makes `-check-keys` ask for it (a key lost from `combos/` whose fixture id the allow list covers for the base kinds is covered too).

How `truth-diff` handles them (G13-TD; the registry of G12 means a file and an `init()`, no change to the others):

- `harness/truthdiff/combos.go` registers `combo-flow` (reads `combos/*/truth/*.flow.jsonl`, key as above) and `combo-calls` (as `calls`, over `combos/*/truth/*.calls.jsonl`), and the coverage reader flattens the `combos` rows. They are in the summary table as their own rows, so a release shows "combo-flow" apart from "flow".
- **Reasons.** An added combo row is `added`. The structural rule of G12 would call it `new-syntax` (the fixture is not in old); G13-TD makes it `new-program` for the combo kinds and the `@` coverage ids, because they are new generated programs, not a new syntax. No `Truth-Reason:` trailer and no `reasons.json` entry is needed for it; a `fix` of a context shape that changes a verdict still gets `template-fix` from the title as in G12.
- **`-check-keys`** reads the old tag's `combos/` tree too: once a tag has combos, a lost key is an error unless allowed. For the first G13 release the old side has no `combos/` and the check passes.
- A new field (`ctx`, `combo`, `hops`) in the row format is counted once per kind (G12, section 1.1), and the `type` default rule is not affected.

## 5. 0-5: The generator follow-ups held over from the G10 review

The three items are follow-ups of the review of PRs #357 and #374, read with `gh api`:

| item | where it came from | needed in G13? | decision |
|---|---|---|---|
| a placeholder that switches by type: **`{PARSE}`** | #357: the AdjacentStrings body of Dart picks the parse by `({ZERO} is int ? int.parse(q) : q) as {TYPE}`, a type test on a literal; "a per-variant body or a `{PARSE}` placeholder would read more plainly" | **No.** A combination reuses the base body unchanged, now inside the function of the context; with `int` only there is one type. If a base body gets a `{PARSE}` later, the combination gets it for free, because the generator renders the same entry | not built for G13. It stays a follow-up of the base tables |
| **per-type bodies** | #374: the int helper of the Go ordering rows is an identity call (`return v`), and eq/ne hides `& 1` in the helper; "if the harness gets per-type bodies, put the int body back inline" | **No.** G13 is `int` only (the user's answer 3), so there is one body | not built |
| a placeholder that **capitalises the first letter of a type name** (`flowKeyInt`, not `flowKeyint`) | #374: the helper names are made by pasting `{TYPE}` into a name | **Only for strings.** The `int` contexts have fixed names (`ctxCall`, `ctxStore`); a per-type name appears only when the strings are added and a non-generic context needs one function per type | built with **G13-STR**, the follow-up that adds the strings by the same rule (`E`/`I` of the `string` flows): one more replacement (`{TYPE_CAP}`) in `harness/gen/flow.go` next to `{TYPE}` (about 10 lines and a test). It changes `harness/gen`, which the Rust shared hash covers, so it is a task of the serial chain; not queued now |

None of the three changes a base table or a row, which G13 does not touch.

## 6. 0-6: Numbers and time

### 6.1 What is measured today, and the per-unit costs derived from it

All from CI run **47769108039** (push of `1eb8fb45`, jobs from `gh run view --json jobs`, the whole run from `created` to `ci-ok`): the run is **3 min 56 s**; `dart` **3 min 16 s** (the longest), `go` **2 min 47 s**, `rust` **1 min 52 s** (a push to main: the full take); `changes` 18 s starts the run. The steps inside a job could not be read (logs are not readable from the sandbox); the take steps come from `docs/CI-TIME.md` (G10, run 47674181823): Go 36 s for 221 fixtures and 834 variants, Dart about 86 s for 250 and 1,133, Rust 83.4 s wall for 342 and 1,259 (summed build 303 s, run 26 s).

Two local runs on this Mac measure the per-fixture cost: `take-truth -lang go -only` of 34 fixtures took 5.1 s (0.15 s per fixture, CI: 0.16), and `-lang dart` of 18 fixtures 9.4 s (0.52 s per fixture with the start-up, CI: 0.34).

The cost model is `take = fixtures × b + variants × r`. `r` is the cost of one more variant of an existing fixture, taken from the G9 → G10 growth in `docs/CI-TIME.md` (string variants only: Go +392 variants +4 s, Dart +531 +18 s, Rust +582 +4 s of the 11 s), so **`r` is about 10 ms (Go), 34 ms (Dart), 7 ms (Rust)** per variant and then `b = (take − variants × r) / fixtures` is **0.125 s, 0.19 s and 0.22 s** per fixture.

### 6.2 The estimate for G13

| | Go | Dart | Rust |
|---|---:|---:|---:|
| contexts | 9 | 8 | 9 |
| fixtures | 166 | 214 | 237 |
| flow variants (rows) **(changed: Go, Rust)** | 3,213 | 3,920 | 4,527 |
| flow rows (the truth) | 3,213 | 3,920 | 4,527 |
| calls rows, at least (one edge into the context's function for each context with a call: 7 in Go and Rust (all but `field`, `elem`), 6 in Dart; `(E+I+C) × contexts with a call`) | 2,499 | 2,940 | 3,521 |
| cfg rows | 0 | 0 | 0 |
| `take-truth` (`fixtures × b + variants × r`) | 166×0.125 + 3,213×0.010 = **53 s** | 214×0.19 + 3,920×0.034 = **174 s** | 237×0.22 + 4,527×0.007 = **84 s**; **to 135 s** with a crate `ext` built per fixture (not measured: the build is 96% of the Rust take, and the second crate adds a rustc call) |
| `generate` + diff + check-grammar of the combos | 2 to 4 s | 2 to 4 s | 2 to 4 s |

The calls rows are a **lower bound**: they count the edges into the contexts only (8,960 in all); the calls inside the bodies (helpers such as `flowPick`, implicit calls) are in the truth too and are known only when the first task runs (today's base calls truth is 264, 510 and 451 rows for 166, 215 and 237 fixtures, 1.6 to 2.4 a fixture, and a representative covers a part of a base fixture's calls). The size on disk, derived from today's average line (`cat truth/*/*.flow.jsonl`: 604,996 bytes in 3,240 lines, 187 bytes; calls: 165,706 bytes in 1,225 lines, 135 bytes) with about 200 bytes of `ctx`, `combo` and `hops` added to a flow line: 11,660 × 390 + 8,960 × 135 is about **5.8 MB**, against 0.77 MB of flow and calls truth today.

The run costs of the check (4 source values, up to 8 decision sequences per variant) are inside `r`; the measured `r` already contains the check of a variant. The hops check (section 3.2) reads the calls file once per fixture: under 1 s in all. A body now runs inside a call (or a closure), which adds a frame per run; it is not measured and is inside the spread of `r`.

### 6.3 The CI time

Today's jobs plus the take of the combos in the same job (the way every earlier stage did it):

| job | now | + combos | |
|---|---:|---:|---|
| `go` | 2 min 47 s | **3 min 45 s** (changed from 3 min 40 s) | |
| `dart` | 3 min 16 s | **about 6 min 10 s** | |
| `rust` (on main: full) | 1 min 52 s | **3 min 20 s to 4 min 10 s** (changed) | |
| **the whole run** | 3 min 56 s | **about 6 min 50 s** (the Dart job decides: 3 min 56 s + 2 min 54 s) | |

**This is over the budget of 6 minutes**, so the work is split, as the task says. Options:

| option | what | Dart job | whole run | cost |
|---|---|---:|---:|---|
| **A. A job of its own per language, in parallel** (the user's answer 4: yes) | `combos-go`, `combos-dart`, `combos-rust` in `ci.yml`, each runs `scripts/ci/<lang>.sh combos` (generate + diff, take-truth of the combos, the checks) and `ci-ok` needs them | the existing `dart` job is unchanged, **3 min 16 s**; `combos-dart` 20 s + 15 s + 174 s + 10 s = **3 min 40 s**; `combos-go` about 1 min 40 s; `combos-rust` about 2 min 10 s to 3 min | **about 4 min 5 s** (the `changes` 18 s plus the longest job; unchanged by the changes of this version) | a change to `.github/workflows/` (the user approves it when the PR comes); 3 more runners in parallel |
| B. Changed fixtures on a PR, everything on main (as Rust does) | a hash per combo fixture and `-skip-unchanged` for the three languages | PR: small; main: about 6 min 10 s | PR fine, **main about 6 min 50 s** | does not fix main; every G13 PR changes the harness, so every PR takes everything (the shared hash moves) |
| C. Fewer contexts for Dart | 4 of 8 contexts in Dart: `take = 214×0.19 + 1,960×0.034 = 107 s` | about 5 min 10 s | about 5 min 50 s | the budget is met by a rule that makes Dart different, against "same for the three languages" |

**Decision: A** (approved by the user in principle). The scripts do the work (`scripts/ci/<lang>.sh combos` is a mode of the existing script; the existing steps and group names do not change), so only the three job blocks and the `needs` of `ci-ok` are in the workflow. No `fresh_process` row is used anywhere.

**Estimates are estimates**: the same as in G12-PLAN §6, they are derived from the model above, and G13-CHECK measures them on main (run time of each job, `take-truth` times with the existing `-timings` for Rust).

## 7. 0-7: Release cuts, and the first release body

### 7.1 The unit of a minor tag: one language

The ratchet of a user (rivus) is per language: its Go tests, its Dart tests and its Rust tests are separate, and a baseline is keyed `(lang, fixture, id)`. So the step by which the user widens a ratchet is a language (the user's answer 5). **One minor tag per language**, each with all its contexts:

| release | contents | the tasks it holds |
|---|---|---|
| R0 (patch or none) | the tools: `harness/combos`, truth-diff kinds, runtime changes, CI jobs; no truth | G13-CORE, G13-TD, G13-TRUTH-GO, G13-CI-JOBS, G13-TRUTH-DART, G13-TRUTH-RUST |
| R1 minor | `combos/go`: 9 contexts, 3,213 flow rows | G13-GO-1, G13-GO-2, and the Go cells of G13-COV |
| R2 minor | `combos/dart`: 8 contexts and the `n/a` `ref`, 3,920 flow rows | G13-DART-1, G13-DART-2 |
| R3 minor | `combos/rust`: 9 contexts, 4,527 flow rows | G13-RUST-1, G13-RUST-2 |

Why not one release per context: a context is 357 to 503 rows per language, which would be 26 releases (9 contexts × 3 languages, minus Dart's `ref`), or 9 releases that each move all three languages' baselines; and a user does not widen a ratchet by "the closure context in some languages" unless it is done language by language anyway. Why not one release for everything: a user gets 11,660 new rows at once and cannot see which language moved their baseline. The release of a language is cut by the operator merging the release PR after that language's last task (the order of the tasks of section 8 makes the cuts possible: no task of a language is left half-done in a release PR that also holds another language's).

**Labels.** A PR that adds or changes combo truth, or the coverage rows of `combos`, is `feat:` and gets the `minor` label (`feature` for `release.yml`); the tool PRs (`harness/combos`, `truthdiff`, `harness/truth`, `rt`, `scripts/ci`, `.github/workflows`) leave the truth byte-identical and get **no** `minor` label, whatever the `pr` skill says; the docs PRs get none; **no PR gets `major`**, and no text proposes one. The release-PR check of G12 (`scripts/ci/release-version.sh`) enforces it both ways: it fails a patch release that has a truth change and a minor release that has none. It needs `truth-diff` to see the combos, which is why G13-TD is before the first truth task (section 8): without the kinds, R1 would look like "no change" and be a patch.

### 7.2 Keeping the first G13 release body readable (the G12 check, follow-up 6)

G12 left it open that the v0.3.0 body was 119,320 characters, near GitHub's 125,000, "even after trimming", and that G13 adds many rows. What is on main now is different (#463, `scripts/release-notes.sh`): **the body keeps the summary only**, the per-row lists are in the report's `-max-bytes 1` form (each group keeps its heading, the per-language counts and the pointer), and v0.5.1's body is **4,575 characters**. The 119 KB of v0.3.0 is the old form with row lists; it has 149 headings, and a heading is a group of `(kind, reason, PR)`, not a fixture. So the size of a body grows with the number of **(kind, reason, PR) groups**, not with the 11,660 rows. For a G13 language release: 2 combo kinds (`combo-flow`, `combo-calls`) plus the coverage rows, each in the groups of the 2 or 3 truth PRs, about 8 groups, 150 to 300 characters each with the per-context counts: **2 to 3 KB added**, about 8 KB for the body.

Two things keep it readable, both in G13-TD (code and test), neither in a workflow:

1. The report counts a combo group **per context** inside the group (9 lines at most: `closure: 357 rows`), so the first lines say which context a PR added; the heading lists the reason `new-program`.
2. A test renders a synthetic G13 report (3 languages × 2 kinds × 9 contexts × 5 PRs, every group "added") and fails if the body block is longer than **20,000 characters** or if the summary table or the reasons are cut. Not measured on a real release yet; **who checks: the operator, at R1 and again at R3**, by running `scripts/release-notes.sh <tag>` locally before merging the release PR (the same check as G12's item 6) and reading the body once published; G13-CHECK records the sizes.

## 8. 0-8: Task list and dependencies

One task = one PR of about 200 code lines (tests, docs and generated files not counted). No stack is needed: no task needs the code of another before it merges, and every task is under the size. A truth-changing task's generated files are counted as such.

**The ordering rules this plan keeps.**

- **`harness/truth`.** Any change to the Go files of `harness/truth` or the packages it imports (`harness/gen`, `harness/wrap`, `harness/table`, `harness/rt/*`, `harness/coverage` if imported) changes the Rust shared input hash, and every Rust fixture's truth is then retaken. So one task at a time changes them, in a chain: **G13-TRUTH-GO → G13-TRUTH-DART → G13-TRUTH-RUST** (and the follow-up G13-STR, when it is queued). The generator `harness/combos`, `harness/truthdiff`, `harness/coverage` (if it is not imported by `truth`; it is imported by `truthdiff`, not by `truth`; the first task checks with `go list -deps`, as `TestRustTakeGoFilesAreListed` does), `scripts/` and `docs/` are outside the hash.
- **Generated files.** `combos/<lang>/` is written by the tasks of one language only, so tasks of different languages write disjoint files and can run in parallel; within a language, the two tasks are in order. `COVERAGE.md` and `coverage.json` are not committed. `truth/`, `fixtures/` and `perf/` are written by no G13 task.
- **Go standard library only** for tools and generators (DESIGN.md §9); no dependency is added.

```
Wave 0:  G13-CORE      G13-TD       G13-TRUTH-GO
Wave 1:  G13-GO-1 (CORE,TD,TRUTH-GO)   G13-CI-JOBS* (CORE)   G13-TRUTH-DART (TRUTH-GO)
Wave 2:  G13-GO-2 (GO-1)   G13-DART-1 (TRUTH-DART, CI-JOBS)   G13-TRUTH-RUST (TRUTH-DART)
Wave 3:  G13-COV (GO-1)    G13-DART-2 (DART-1)               G13-RUST-1 (TRUTH-RUST, CI-JOBS)
Wave 4:  G13-RUST-2 (RUST-1)    G13-DOC (COV, GO-2, DART-2)
Wave 5:  G13-CHECK (all)       * needs the user's approval (.github/workflows/)
```

Three developers fit in waves 0 to 3 and two in wave 4: wave 0 has three independent tasks; the chain of the truth tasks is the longest path (waves 0, 1, 2), then the per-language pairs go in parallel.

| task | title | depends on | size (code) | label | notes |
|---|---|---|---:|---|---|
| G13-CORE | `feat(combos): the representative rule, reps.json and the generator core` | none | ~200 | none | new package `harness/combos` (not imported by `harness/truth`), `gen-combos` command, the rule of 1.2, `reps.json` for the 3 languages (generated), the context-template format (the body, the parameter, the markers of 3.2, the copy of an assigned parameter), `check-grammar` rows for the checks of 1.2; no context yet, so no fixture and no truth |
| G13-TD | `feat(truthdiff): combo-flow, combo-calls and combo coverage rows` | none (the layout of 2.3 is fixed by this plan) | ~150 | none | section 4.2 and 7.2: the kinds, `new-program`, the `-check-keys` reading, the 20,000-character test; empty trees give no change |
| G13-TRUTH-GO | `feat(truth): take-truth of a combos set, calls from the flow runs (Go)` | none (needs only the layout) | ~180 | none | **changes `harness/truth` (serial)**: a `-set combos` root for `take-truth` and `check-grammar`, the call log kept by `rt.RunFlows` per variant, the hop check of 3.2, the `ctx` and `combo` fields; Go only; tested on a hand-made fixture in `testdata`, no committed combo yet |
| G13-GO-1 | `feat(combos): Go, seven in-file contexts` | CORE, TD, TRUTH-GO | ~180 + generated | **minor** | contexts `call`, `closure`, `iface`, `field`, `elem`, `generic`, `ref` (`templates/go/combos`); `combos/go` fixtures and truth (166 fixtures); `scripts/ci/go.sh` gains the group "Check the combos" (generate + diff, `take-truth -set combos`, diff); the PR body states the measured take time against 53 s |
| G13-CI-JOBS | `ci: combos jobs per language` | CORE | ~40 (YAML) | none | **needs the user's approval** (`.github/workflows/ci.yml`; the user said it will be approved when the PR comes): `combos-go`, `combos-dart`, `combos-rust`, `ci-ok` needs them; `scripts/ci/<lang>.sh combos` as a mode (the Go step of GO-1 moves into it); `jactionlint` clean |
| G13-TRUTH-DART | `feat(truth): combos for Dart (calls from the flow runs, wrapping of other files)` | TRUTH-GO | ~200 | none | **changes `harness/truth` and `harness/wrap` (serial)**: `--flows` keeps the call log; the wrapper handles a `part` file and a library of the fixture (today only `fixture.dart`); the Dart `ref` n/a table |
| G13-GO-2 | `feat(combos): Go, the file and pkg contexts` | GO-1 | ~100 + generated | **minor** | `carrier.go`, `carrier/carrier.go` with its own `sink` over `rt`; the PR says whether the `//file:` mechanism takes a file of the package root as the sketch says |
| G13-DART-1 | `feat(combos): Dart, six in-file contexts` | TRUTH-DART, CI-JOBS (merged), CORE, TD | ~170 + generated | **minor** | `call`, `closure`, `iface`, `field`, `elem`, `generic`; the take (+174 s) is in `combos-dart` |
| G13-TRUTH-RUST | `feat(truth): combos for Rust (calls from the flow runs, other files, the ext crate and the runtime for it)` | TRUTH-DART | ~200 | none | **changes `harness/truth`, `harness/rt/rust`, `harness/wrap` (serial)**: the shared hash moves once; `-arch-only` retakes the ~28 `arch` rows (the existing step of `rust.sh`) and the PR says so; it decides how the second crate reaches the sink and the probe (2.2, notes) |
| G13-COV | `feat(coverage): the Contexts section, coverage.json combos, the site matrix` | GO-1 | ~200 | **minor** (adds coverage rows for Go; the Dart and Rust cells appear in their own PRs) | section 4.1; golden tests with `harness/coverage/testdata` |
| G13-DART-2 | `feat(combos): Dart, the file and pkg contexts` | DART-1 | ~100 + generated | **minor** | `part` file and `carrier/carrier.dart` |
| G13-RUST-1 | `feat(combos): Rust, seven in-file contexts` | TRUTH-RUST, CI-JOBS, CORE, TD | ~180 + generated | **minor** | as GO-1 for Rust; the shared hash is already moved by TRUTH-RUST, so this PR retakes only its fixtures in PR mode |
| G13-RUST-2 | `feat(combos): Rust, the file and pkg contexts` | RUST-1 | ~100 + generated | **minor** | `#[path]` module and the `ext` crate |
| G13-DOC | `docs: combos in DESIGN.md (§5b), README` | COV, GO-2, DART-2 | docs | none | DESIGN.md "Combos (G13)": the rule, the tree, the row format, the kinds; README "Using a version": what a combo row is, the `combo` string and how to widen a ratchet; no code |
| G13-CHECK | `docs: G13 check` | all | docs | none | the closing task, below |

**Task bodies (what each must do beyond its title; what it must not do).**

- **G13-CORE.** `harness/combos`: `Reps(lang, root) → map[fixture]Rep` as 1.2 (reads `templates/<lang>/meaning` through `harness/table` and `truth/<lang>/*.flow.jsonl`), `reps.json` writer and checker (a recorded entry is never recomputed; checks of 1.2), the `Context` list per language (Dart without `ref`, with the `n/a` reason), the context-template loader (`templates/<lang>/combos/<ctx>.tmpl`, `{TYPE}`, the position markers of 3.2, the body and its parameter), the command `gen-combos -lang L` (writes `reps.json` only until a context template exists), tests: the counts of section 1 for the three languages (191/276/266 representatives, 166/214/237 fixtures) as the golden, stability (a flow added to a base row does not change an entry), a row without `int` control is an error. Does not render any fixture.
- **G13-TD.** As 4.2 and 7.2. Tests: an empty `combos/` on both sides is no change; a combo row added is `added`, `new-program`; a moved hop is `moved`; `-check-keys` fails on a lost key and passes with an allow entry; the 20,000-character test; the digest of a kind that has no rows is stable.
- **G13-TRUTH-\*.** As 3.1 and 3.2: where the flow runs keep the call log (Go `rt.RunFlows`, Dart `--flows`, Rust `rt::driver_flows`), the write of `combos/<lang>/truth/<id>.calls.jsonl`, the hop check, the `-set combos` root. Each also states in its PR the effect on the Rust shared hash and on the Rust job (TRUTH-GO and TRUTH-DART change it, TRUTH-RUST too: three retakes of every Rust fixture, each a full take of 84 s on main and in PR mode; known and accepted by the plan). Each must leave `truth/`, `fixtures/` and `perf/` byte-identical (`generate` and `take-truth` diff clean).
- **G13-\*-1 / -2.** The context shapes as 2.2, the generated tree, the CI step of the language; the PR's `## Testing` says that the check by running passed for all rows and gives the measured `take-truth` time against the estimate of 6.2; a pair that failed the check is reported, not hidden (1.2). They change `templates/<lang>/combos/`, `combos/<lang>/` and `scripts/ci/<lang>.sh` and nothing else.
- **G13-CHECK** (docs only, like the G10, G11 and G12 checks; on main with everything merged): writes "G13 check" in DESIGN.md §10. It records each condition of the goal with its evidence: **0** a combination rule and its counts (the table of 1.2 recomputed from the committed `reps.json`, `check-grammar` passing, the same number of rows as the plan or the difference explained); **1** every context in every language has fixtures and truth (a matrix from `coverage.json`'s `combos`, no `todo` cell, every `n/a` with its reason: Dart's `ref`), and the run check passes for every row; **2** the truth: flow rows with `ctx`, `combo` and `hops`, calls rows taken by running, no hand-written row (the commands that show it), implicit calls present (count of implicit rows of the representatives against the base), and "G13 only adds": `truth-diff` from the last pre-G13 tag to main shows no change of an old kind (`moved`, `verdict`, `fields`, `removed` all 0 for the six old kinds); **3** the coverage table and the keys: the `combos` section, `-check-keys` against the first G13 tag, `grep` of a `combo` string finds its flow and calls rows; **4** the time and the releases: CI time per job on main against 6.2 and 6.3, the three release bodies' sizes against 7.2 (the operator's check), the labels used (no `major`), the follow-ups of section 10, and the `check-scale` hint still held. It changes nothing to make a condition hold; what is wrong is a follow-up item.

## 9. The user's answers, and what is open

The questions of the first version and the user's answers of 2026-12-07 (the review of PR #465). The plan above is written for these answers.

| # | question | answer | where it is in the plan |
|---|---|---|---|
| 1 | the contexts | **add `ref` now**: a value written out through a Go pointer argument or a Rust `&mut` argument is often missed in real code; Dart has none, its cells are `n/a: no references`; `ref` is the 9th context | 0, 1, 2.2, 3.2, 6 |
| 2 | the narrowing rule | the representative rule: yes | 1.2 |
| 3 | the type | `int` only; strings later by the same rule, as the follow-up G13-STR | 5, 10 |
| 4 | the CI split | split the jobs by language: yes; the user approves the `.github/workflows/` change when that PR comes | 6.3, G13-CI-JOBS |
| 5 | the release unit | one minor release per language | 7.1 |
| 6 | nesting | decide after the G13 numbers are in | 2.4 |
| 7 | the tree | `combos/`: yes | 2.3 |
| 8 | where the source enters | **redone** (the user: a pass-through carrier does not measure the combination of syntax and context, since a tool that handles the one carrier passes every row): the syntax of the row is inside the context, the sink stays in the body; the return direction is not built | 2.1, 2.2, 3.2, 10 |

**What changed with answer 8 and answer 1**, in numbers (the user asked for the difference to be visible): the row count rose from 10,800 to 11,660 (only `ref` in Go and Rust: Go +357, Rust +503; Dart is unchanged; the redone shape changes no count); the fixtures stay 617; the release cut and the CI split are unchanged, and the estimated times move only for Go (49 s to 53 s) and Rust (80 to 130 s to 84 to 135 s); the whole CI stays about 4 min 5 s with the split and about 6 min 50 s without it.

**Open points** (none needs an answer to start; each is decided by the first task that meets it and said in its PR):

1. **Rust `pkg`: how the second crate reaches the sink and the probe** (2.2, notes). G13-TRUTH-RUST decides between function pointers and a runtime crate, and asks if neither works.
2. **Whether Go `//file:` takes a file at the package root, and whether Dart and Rust wrapping takes other files** (2.2, notes): the first task of each language reports; if the existing mechanism does not work as sketched, it asks.
3. **The real calls row count, take times and release body size** (6.2, 7.2): measured by G13-CHECK.

## 10. What this plan leaves out

- Implementing anything; any change to `DESIGN.md`, templates, fixtures, truth, perf, harness, CI or `.github/`.
- The `check-scale` toolchain-mismatch hint (held by the user); changes to `.github/ghmint/`, rulesets or repository settings.
- A tool adapter or comparison (`harness compare`): G13 makes the rows a user can score against; scoring is the user's.
- Measurements that cannot be taken before the code exists: the real calls row count (6.2 is a lower bound), the real `take-truth` time (6.2 is derived from per-unit costs), and the real release body size (7.2). G13-CHECK takes them.

**Follow-ups (not in G13; each needs the user's decision to queue):**

- **The return direction** (the user: "do not build it in G13"). The body computes the result and **returns** it, and the caller passes the returned value to the sink. It needs the sink rewritten as a `return` in the body (the meaning tables put the sink in the body, so every body would be rewritten, per language), a different `hops` set (`return-result` at the callee and the caller), and a representative rule of its own. The edge `return-result` and the names of 3.2 are left free for it.
- **G13-STR: strings.** The same rule on the `string` flows (`E`/`I` of the positive `string` flows and the string control), `{TYPE_CAP}` for per-type names (section 5), carriers per type in the non-generic contexts. The strings roughly double the positive rows (the full product grows by 7,227 from (c) to (c'); the rule's own count is made by G13-CORE's golden when it is queued); one task of the serial `harness/gen` chain and three of the languages' pairs.
- **Nesting** (2.4), **a `kill` control per context** (3.2), a **cfg truth of the body inside a callee** (3.1), a Dart **mixin** form for `iface` (2.2).
