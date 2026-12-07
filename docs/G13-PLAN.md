# G13 plan: syntax × context combinations (the value of each syntax kind carried through functions, files and packages)

Status: a plan, docs only. No template, fixture, truth, harness, CI or DESIGN.md change. It decides what G13 builds, shows the counts and the time it would take, asks the user eight questions (section 9) and splits the work into tasks (section 8). The operator shows it to the user; no G13 task is queued until the user approves it.

Sources, as read when this was written (main at `1eb8fb45`, 2026-12-07):

- `docs/DESIGN.md` §2 (marks, calls), §3 (truth format, "Row keys"), §4 (meaning tables, the check by running), §5, §5a (truth-diff, version rule), §6 (CI, Rust shared input hash), §7.1 (scale generators and their packages form), "G10 check" and "G12 check" (item 6: the release body size, held for G13); `docs/G10-PLAN.md`, `docs/G11-PLAN.md`, `docs/G12-PLAN.md` (shape of this document); `docs/CI-TIME.md`.
- The committed truth and tables of main, counted with a throwaway script (not committed): `truth/<lang>/*.flow.jsonl` for the flow rows, `harness coverage -o <dir>` (`coverage.json`) for the rows of the table, `templates/<lang>/meaning/*.json` for the `via` words.
- Timings: CI run 47769108039 (push of `1eb8fb45`, `gh run view --json jobs`), the G10 and G11 runs of `docs/CI-TIME.md`, and two local `take-truth -only` runs on this Mac (below). The step logs of CI cannot be read from the sandbox, so a step time is a job time minus its known parts.
- The follow-ups held over from the G10 review (0-5) were read from the review texts of PRs #357 and #374 (`gh api .../pulls/<n>/reviews`); the operator's follow-up list is not in the repository.
- goals.md is not in the repository; "conditions 0 to 4" are read as the task text lists them (0-1 to 0-8 and the closing task).

## 0. Summary of the decisions

| point | decision |
|---|---|
| contexts | **8**, as the task lists them: `call` (argument and return value), `closure` (capture), `iface` (method of an interface / abstract class / trait), `field` (store and load), `elem` (element of a collection), `file` (another file), `pkg` (another package: Go package, Dart library, Rust crate), `generic` (generic function). No context is dropped; one is proposed for later, not now: `ref` (a value written through a pointer or `&mut`; Dart has none), question 1 |
| what a combination is | one **representative flow** of a base row with value-flow truth, carried through one context: the source value goes through the context's carrier first (`s := source()`, `cv := <carrier>(s)`), and the variant's own code then runs on `cv` as it does on `source()` today. The flow ends at the same sink |
| 0-1 the choice | **mechanical, by one rule**: per base row with flow truth, the first positive `int` flow of the meaning table that is explicit, and the first one that is implicit; plus the row's `ctrl-1`; each × all 8 contexts. Recorded once in a generated, committed `combos/<lang>/reps.json`; a check recomputes the rule and fails on a row without an entry or an entry that does not exist. **10,800 flow rows** (Go 2,856, Dart 3,920, Rust 4,024) in 617 fixtures. The full product is 16,808 positive rows (with strings) or 8,848 table rows × contexts; section 1 |
| 0-2 shape | a new top-level tree `combos/<lang>/` (fixtures, truth, `reps.json`, `_meta.json`), **outside** `fixtures/`, `truth/` and `perf/`, so nothing existing changes. One fixture per base row (not per pair), all 8 contexts in it. No nesting of contexts; section 2 |
| 0-3 truth | today's mechanism is enough for flow (marks, meaning tables, check by running); two additions, both taken by running: the **calls truth is taken from the flow-check runs** (today the variants' calls are not in any truth) and each flow row has **`ctx` and `hops`** (the edges the value takes in the carrier, with positions from the carrier text). No cfg truth for combos (reason in section 3); section 3 |
| 0-4 coverage | a new section "Contexts (G13)" in COVERAGE.md and the site, a new key `combos` in coverage.json (the rows' ids are `<lang>-<fixture>@<ctx>`); the existing rows do not change. truth-diff gets the kinds `combo-flow`, `combo-calls` and the coverage ids of `combos`, keyed as the G12 rule says; section 4 |
| 0-5 follow-ups | none of `{PARSE}` (#357), per-type bodies (#374) and the capitalised type name (#374) is needed for G13 as decided (int only, carriers typed by `{TYPE}`); the capitalised name is needed only if question 3 is answered "strings too" and is then one placeholder; section 5 |
| 0-6 numbers | derived from measured per-fixture and per-variant costs: **take-truth +49 s (Go), +174 s (Dart), +80 to 130 s (Rust)**. In today's jobs the whole CI would be about **6 min 50 s** (Dart job 6 min 10 s): over the 6 minute budget. With the combos in jobs of their own that run in parallel (needs approval, question 4) the whole CI is about **4 min 5 s**; section 6 |
| 0-7 releases | **one minor release per language** (Go, then Dart, then Rust), each with all 8 contexts. A PR that adds combo truth gets `minor`; the harness, tool and CI PRs get none; never `major`. The release body keeps its summary-only form, and a test of the task G13-TD fails when a synthetic G13 report is longer than 20,000 characters; section 7 |
| 0-8 tasks | 15 tasks in 6 waves, no stack; three tasks change `harness/truth` and run one at a time; one task changes `.github/workflows/` (approval); the last is "G13 check"; section 8 |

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

The products with the 8 contexts:

| product | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| (a) every row of the table × 8 | 1,856 | 2,472 | 4,520 | 8,848 |
| (b) every row with flow truth × 8 | 1,328 | 1,720 | 1,896 | 4,944 |
| (c) every positive `int` flow × 8 | 2,464 | 3,696 | 3,976 | 10,136 |
| (c') every positive flow, `int` and `string` × 8 | 4,264 | 5,928 | 6,616 | 16,808 |

(a) is not a candidate: a row without flow truth (`n/a`, `no-value`, `same-path`: 66, 94 and 328 rows) has no source to carry, and a combination without flow truth would have only calls, which the carrier alone gives (section 3). (c') doubles (c) with a type axis that is not the question of G13 (question 3).

### 1.2 The decision: one representative per kind of path, by a rule

**Why not (c).** The point of a context is *how the value enters the syntax*, not how the syntax moves it on: the other flows of a base row (the second operand, the `else` branch, the receiver) are already in the base truth, and they all start with the source in some slot. Carrying every one of them through 8 contexts repeats the carrier 4 times over for no new information. Two paths do differ for a context: an explicit flow and an implicit one (control dependence: the carried value is then in a condition, which a tool treats differently from a value moved by assignment). Both are kept. (c) is 15,072 variants with its controls, 40% more than the chosen set (10,800), for the same carrier behaviour.

**The rule** (code in `harness/combos`, task G13-CORE; it reads only the committed meaning tables and truth):

1. For each base row with flow truth: `E` is the first flow of its meaning entry, **in the table's order**, with `type` `int`, `flow: true` and `implicit: false`; `I` the first with `implicit: true`. A row has an `E`, an `I` or both (Dart: 13 rows have only `I`).
2. `C` is the row's `ctrl-1` (its first control of type `int`). A row without one is a generator error (none today).
3. The representatives of a row are `E`, `I` and `C`. Each is placed in each of the 8 contexts: `<flow id>--<ctx>` (`if-then--closure`, `ctrl-1--pkg`).
4. **Stability.** The result of the rule is written once to `combos/<lang>/reps.json` (generated, committed, never edited by hand): `{"fixture": {"E": "<flow id>", "I": "<flow id>", "C": "ctrl-1"}}`. The generator and `check-grammar` apply the rule **only to a row that has no entry**: the entry of a row that has one is never recomputed, so a flow added to a base row later cannot change an existing combination or its key (the ID rule of G12). The checks: every row with flow truth has an entry, every entry's flow ids exist in the base truth with the same `type` and `implicit`, and an entry is removed only with its row.

This is mechanical (a program applies it, a check enforces it), uses no judgement per case, and is the same for the three languages.

**The counts it gives** (the `E` and `I` rows are rows of the base truth with a positive `int` flow of that kind; `C` is one per row with a positive `int` flow):

| | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| base rows with an `E` | 153 | 201 | 213 | 567 |
| base rows with an `I` | 38 | 75 | 53 | 166 |
| representatives `E` + `I` | 191 | 276 | 266 | 733 |
| controls `C` (rows with a positive `int` flow) | 166 | 214 | 237 | 617 |
| fixtures (one per such row) | 166 | 214 | 237 | 617 |
| flow rows per context (`E` + `I` + `C`) | 357 | 490 | 503 | 1,350 |
| **positive rows** (`E` + `I`) × 8 | **1,528** | **2,208** | **2,128** | **5,864** |
| **control rows** `C` × 8 | **1,328** | **1,712** | **1,896** | **4,936** |
| **flow rows in all** | **2,856** | **3,920** | **4,024** | **10,800** |

Per language and context (every context has the same count, because every representative fits every context, below): Go 357, Dart 490, Rust 503 flow rows; 8 contexts each.

**Does every representative fit every context?** The carrier wraps the value *expression* that the meaning table already writes as `source()`; every slot of a meaning entry is such an expression (the generator already writes `source()` in it), so `cv` can stand there. The cases that could differ (a body that needs the call at its own place, for example inside a branch) change only *when* the carrier runs, never what the sink sees, because `source()` is constant inside one pass of the check; the check by running confirms it per row. If a pair fails the check, the task fixes the generator rule, never the truth; if no rule works for a row, the pair becomes an `n/a` row of the coverage table with a reason in `templates/<lang>/combos/na.json` (reviewed like a template; a reason of "hard" is refused as everywhere). The plan expects none, and G13-CHECK counts them.

## 2. 0-2: The fixture shape per context

### 2.1 What a combination looks like

A base variant today (Go, `IfStmt` `if-then`; the Dart and Rust forms are the same shape):

```go
func flow_if_then() {
	x := source()
	if rt.D() { x = 20 }
	sink(x)
}
```

The combination `if-then--call`: the generator emits, before the body's first line, two lines (one call per line in Go, DESIGN.md §2.3), and the body's `source()` becomes `cv`:

```go
func flow_if_then__call() {
	s := source()
	cv := pass(s)        // the context's carrier; the hops of the row are here
	x := cv
	if rt.D() { x = 20 }
	sink(x)
}
```

The flow row: `source` is the position of `source(` on the first line, `sink` is the position of the sink as today, `hops` are the carrier's edges (section 3.2). The control `ctrl-1--call` carries the source to a slot that the sink does not read, as `ctrl-1` does today.

The value is the same for the whole pass, so the carrier changes **where the source enters, not what the sink sees**; the sink's value changes with the source's value exactly when it does in the base row, which the run check (DESIGN.md §4) tests for each of the 10,800 rows: a positive that is not observable, or a control that changes, fails `take-truth`.

### 2.2 The 8 carriers, per language

The carrier text is a short template per language and context (`templates/<lang>/combos/<ctx>.tmpl`); the generator also writes the shared declarations once per fixture. `{TYPE}` is `int` (question 3).

| ctx | Go | Dart | Rust |
|---|---|---|---|
| `call` | `func pass(v int) int { rt.P(..); return v }` / `cv := pass(s)` | `int pass(int v) { p('..'); return v; }` / `final cv = pass(s);` | `fn pass(v: i32) -> i32 { let _a = p(..); v }` / `let cv = pass(s);` |
| `closure` | `cl := func() int { rt.P(..); return s }` / `cv := cl()` | `final cl = () { p('..'); return s; };` / `final cv = cl();` | `let cl = \|\| { let _a = p(..); s };` / `let cv = cl();` |
| `iface` | `type carrier interface{ Get(int) int }`, `type impl struct{}`, `func (impl) Get(v int) int`; `var c carrier = impl{}`; `cv := c.Get(s)` | `abstract class Carrier { int get(int v); }`, `class Impl implements Carrier`; `final Carrier c = Impl();` / `final cv = c.get(s);` | `trait Carrier { fn get(&self, v: i32) -> i32; }`, `struct Imp;` `impl Carrier for Imp`; `let c: &dyn Carrier = &Imp;` / `let cv = c.get(s);` |
| `field` | `var b box; b.f = s; cv := b.f` | `final b = Box(); b.f = s; final cv = b.f;` | `let mut b = Boxed { f: 0 }; b.f = s; let cv = b.f;` |
| `elem` | `e := []int{s}; cv := e[0]` | `final e = <int>[s]; final cv = e[0];` | `let e = vec![s]; let cv = e[0];` (`vec!` is a std macro; `[s]`, an array, is used when the macro's own calls would enter the truth) |
| `generic` | `func passG[T any](v T) T`; `cv := passG(s)` | `T passG<T>(T v)`; `final cv = passG(s);` | `fn pass_g<T>(v: T) -> T`; `let cv = pass_g(s);` |
| `file` | second file of the **same** package: `carrier.go` with `func PassF(v int) int` | a `part` file of the same library: `part 'carrier.part.dart';` with `int passF(int v)` | the module of a second file: `#[path = "carrier.rs"] mod carrier_file;` (relative to `fixture.rs`) |
| `pkg` | package `carrier` in the fixture directory (`carrier/carrier.go`, the mechanism the Go templates already have for packages: `//file: dep/dep.go`, DESIGN.md §2.3); `cv := carrier.Pass(s)` | a library in a directory of the fixture (`carrier/carrier.dart`), imported by relative path, reading the runtime through `package:rivus_bench_rt` as `fixture.dart` does; `cv = carrier.pass(s)` | the library crate `ext/` (the fixture brings it, with its `Cargo.toml` and `src/lib.rs`, and depends on it by path: `rustCrateDirs` in `harness/gen/rust.go` has `ext` today); `ext::pass(s)` |

Notes:

- **Probes.** Every function of a carrier is probed like any function of a fixture (DESIGN.md §2.3): the callee ids are `<file>:<line>:<col> <name>` with the path of the file, so a carrier in another file or package has its path in the id (`carrier/carrier.go:5:6 Pass`), as the Go `dep/dep.go` ids already do. What is **not** there today: the Dart and Rust wrapping of a file other than `fixture.dart` / `fixture.rs` (Go's wrap already takes the files of a package). That is part of G13-TRUTH-DART and G13-TRUTH-RUST, and a risk: the first task of each language says in its PR whether the existing mechanism (Go `//file:`, Rust `ext`) works as the sketch says; if not, it asks.
- **The Rust second crate.** Rust truth is taken with direct `rustc` calls, one fixture at a time (DESIGN.md §2.6, §6). `ext` is already a crate of a fixture there (used for `macro_rules!` of another crate), so `pkg` needs no new mechanism, only the carrier in it; the fixture's `.inputs` hash covers its files. `file` is a module of the same crate, so nothing is added to the rustc line.
- **Dart: what "another package" is.** The task names the Dart library; a fixture directory of `combos/dart` is one package (`pubspec.yaml`, as `fixtures/dart/pubspec.yaml`), so `file` is a `part` of the fixture's library and `pkg` is a second library (own namespace and privacy) in a subdirectory.
- **Determinism.** No carrier has concurrency, a map or a `Future`; the `iface` carrier has one implementation that the program names, so which method runs is fixed; the `d()` of the representative is unchanged. No `fresh_process` row.

### 2.3 Where the files go, and "G13 only adds"

```
combos/<lang>/_meta.json         toolchain, lang_version, flow_sources, contexts, schema (as truth/<lang>/_meta.json)
combos/<lang>/reps.json          the representatives (section 1.2), generated
combos/<lang>/fixtures/<id>/     the fixture of base row <id>: fixture.<ext>, main.<ext>, and the files of file/pkg
combos/<lang>/truth/<id>.flow.jsonl
combos/<lang>/truth/<id>.calls.jsonl
templates/<lang>/combos/*.tmpl   the carriers (new files; no existing template is read differently)
```

`<id>` is the id of the base fixture (`ifstmt--basic`); the files of one language are generated by `harness gen-combos -lang <lang>` and taken by `take-truth` with a set flag (G13-CORE and G13-TRUTH-*). Reasons for a tree of its own, not `fixtures/<lang>` and `truth/<lang>`:

- **Nothing existing can change.** `harness generate` and `take-truth` treat a stray entry of `fixtures/` and `truth/` as an error and remove files of a fixture that is gone; the CI jobs diff both trees; the G12 `truth-diff` reads them as the six old kinds. A new tree needs a new kind in `truth-diff` (G13-TD), which is the honest signal: the combos are rows nobody had.
- **It follows `perf/`** (G11), which is also generated, committed and outside both trees, with its own `meta.json` and a CI step.
- The base fixture of a row is **not** read or copied: a combo fixture has its own copy of the variant functions' text (the generator renders the row's meaning entry again, with the carrier), so a change to `fixtures/` shows in `combos/` only through the generator, as a diff.

**Existing rows do not change.** No file of `fixtures/`, `truth/`, `perf/`, `grammar/`, `templates/<lang>/rows` or `meaning` is edited by any G13 task, with one exception that needs no file change: nothing. (`harness/gen/flow.go` is read, not changed, unless question 3 asks for strings.) G13-CHECK shows it: `truth-diff` from the last tag before G13 to main reports only `added` rows of the new kinds and no `moved`, `verdict` or `fields` change of an old kind. If a task finds that an old row must change, it ends with a question.

### 2.4 Do contexts nest?

**No, not in G13.** Reasons:

- A nested pair (a field inside a closure) is 8 × 8 = 64 ordered pairs, 56 without the identical ones: the count would be 7 times larger (75,600 rows at the chosen rule) and the time with it; there is no mechanical rule that picks fewer without a human choice of which pairs matter.
- The 8 contexts are not independent of one another already: `file`, `pkg`, `generic` and `iface` all end in a call (they differ in where the callee is and how it is chosen), `closure` has a call and a capture, `field` and `elem` have none. The carriers already nest a *function call inside the base row's syntax*, which is the combination the first user asked for.
- A second level is a separate decision with its own table (which pairs, why); question 6 asks if it is wanted, and proposes a later goal with a fixed list of 8 pairs instead of G13.

## 3. 0-3: The truth

### 3.1 Is today's mechanism enough?

- **Marks and `d()`** (control flow): the base row's `d()` and loops are unchanged, the carriers make no mark and no decision. **No cfg truth is taken for combos.** Reason: a context changes how a value moves, not which path runs, and a carrier has one path; the per-function cfg of the carriers would be the same line for every fixture (one run, no marks). The base row's cfg stays in `truth/<lang>/`. (This is a reason, not "hard"; a cfg row of the carrier is also what `scope: func` lines of the calls fixture would add as noise.)
- **Value flow**: the meaning tables and the check by running (DESIGN.md §4) are enough as they are. The rep's flow row comes from the base row's entry (`flow`, `implicit`, `type`, `id`), the position of the source and of the sink from the generated text, and `take-truth` runs each variant for every source value of `_meta.json`'s `flow_sources` with all decision sequences, and fails on an unobservable positive or a control that changes. Nothing new is written by hand: the carriers are templates, the rule of section 1 is a program, and the only table a person writes is the short one below (which edges a carrier has).
- **Calls**: **not enough as it is, one addition.** Today the calls truth is the calls of `fixture()` (the template part); the variants are run only by the flow check, which keeps their sink values and no calls ("Only the template part of a fixture is read, not its value-flow variants (the run never calls them)", DESIGN.md §3). A combination's edges (`pass(s)` called from the variant) are therefore in no truth. G13-TRUTH-* make the flow runs log the calls as `fixture()` runs do (the same probe and call log; the driver's `--flows` mode keeps the log, per variant) and write the union, over variants, source values and decision sequences, to `combos/<lang>/truth/<id>.calls.jsonl`. It is a function of the runs, not a text written by hand, and it uses the unchanged machinery for sites (Go's real columns restored from the AST, Dart/Rust stack frames) and for `implicit`/`kind`/`via`.

### 3.2 The edges a context adds, and how they are written

The flow row has two new fields (a new field in the row format: it is counted once per kind by `truth-diff`, as the G10 `type` was):

- `ctx`: the context's name.
- `hops`: the edges of the carrier in the order the value takes them, each `{"edge", "site", "callee"}` (`callee` only on a call edge). `site` is a `file:line:col` of the committed combo fixture (with the file's path for `file`/`pkg`).

The edge names and their sources (this is the one table a person writes: which carrier markers exist; positions are never typed):

| ctx | hops | where the positions come from | the edge in the calls truth |
|---|---|---|---|
| `call`, `generic` | `arg-param` (the argument at the call, the parameter of the callee), `return-result` (the `return` of the callee, the call's result) | the carrier text has markers `{@arg}`, `{@param}`, `{@ret}`, `{@res}` that the generator replaces by nothing and records the position of, as it does for `source()`/`sink()` | the call: `site` = the call in the variant, `callee` = `<pos> pass` (generic: the generic function; Rust names are normalised without the type arguments, as the Rust probe names already are) |
| `iface` | `arg-param`, `return-result`, and `dispatch` (the call through the interface: the static receiver is the interface, the callee is the implementation) | same markers; `dispatch` is the call site | the call: the callee is the **implementing method** the run observed (`<pos> impl.Get`), explicit, no `via` |
| `closure` | `capture` (the use of the captured variable inside the literal), `closure-call` (the call of the closure value), `return-result` | markers at the use and at the call | the call of the closure: `callee` = `<pos> func-lit`, explicit |
| `field` | `field-store`, `field-load` | markers at the assignment and at the read | none (no call) |
| `elem` | `elem-store`, `elem-load` | markers at the literal and the index | none (no call; no std call: the Rust carrier is an array, not `vec!`, so the macro's calls do not enter the truth) |
| `file`, `pkg` | as `call`, the callee in another file or package | as `call`; ids carry the path | the call, with the callee id `carrier/carrier.go:5:6 Pass` |

**What the check by running does with hops.** (1) The flow check proves the *whole* path: the sink changes with the source (positives) or does not (controls). (2) A new check in `take-truth`, for the contexts that have a call edge, requires that every `arg-param` hop's `(site, callee)` is a line of the taken `combos/<lang>/truth/<id>.calls.jsonl`; a hop that the run did not see fails the take. (3) `field` and `elem` have no call to observe; their hops are checked by the flow check only, and by a **context control**: the control row `ctrl-1--<ctx>` carries the source through the same carrier but to an unused slot, so a tool that treats the container as tainted for all uses is told apart. (A control that *kills* the value inside the carrier is not made: it would add `rep × 8` more rows, 5,864, for one more fact; it is listed as not done in section 10.)

**Calls truth: `via`, `via_entry`, `via_syntax` and implicit calls.**

- The carrier edges have no `via`: the caller is a function of the fixture (an explicit call). A `via`/`via_entry`/`via_syntax` row exists in the combos exactly where the **representative's own code** has it (a `std-callback` trap such as `slices.SortFunc`, a Dart interpolation `tostring`), and it is taken by the same rule as today: from the call site, statically, never from the runtime's frames. The carrier does not change it.
- **Implicit calls** (`defer`, `go`, `range-func`, `getter`, `operator`, Rust `Drop`/`Deref`, ...) of the representative are observed by the same probes, so each appears in the combo's calls truth with its `kind`, `site` and `stmt`; the table row's `implicit_calls` check (both ways, DESIGN.md §2.3) applies to the representative's kinds. **Nothing is dropped**: a representative that has an implicit call has it in all 8 contexts.
- The flow rows' `implicit` field is the base row's (it is a property of the representative's path, which the carrier does not alter); a representative that is implicit stays implicit in each context.
- Nothing is tailored to a tool: a context is a language construct (the table above), the rule is blind to which tools exist, and a tool that finds `closure-call` in the calls truth needs no private name.

## 4. 0-4: The coverage table, the row format and the G12 keys

### 4.1 COVERAGE.md, coverage.json, the site

- **COVERAGE.md** gets a section "Contexts (G13)" after the row table: for each language a matrix, one row per base row with flow truth, one column per context, a cell `template`, `n/a: <reason>` (or `todo` while a language is unfinished); the summary line counts the cells per state; the counts of section 1 are in it (reps, flow rows, calls rows). The existing table and its summary line are not touched.
- **coverage.json** keeps `categories` as it is and gets one new top-level key `combos`: per language `{"contexts": [...], "rows": [{"id", "kind", "variant", "fixture", "ctx", "state", "reason", "reps", "flow_rows", "calls_rows"}], "counts": {...}}`. The `id` of a cell is `<lang>-<fixture>@<ctx>` (`go-ifstmt--basic@closure`): the `@` cannot occur in a fixture id (`[a-z0-9-]`), so it never collides with the id of an existing row. The badges and the site read `categories` only and are unchanged; the site gets one more panel per language (the matrix, filterable by context). The harness change is `harness/coverage` and the site template: G13-COV.
- The state of a cell is computed, not written: `template` when the fixture exists and its truth is committed, `n/a` when `templates/<lang>/combos/na.json` has a reason for it, `todo` otherwise; `check-grammar --no-todo` fails on a `todo` cell once a language is released.

### 4.2 The G12 row keys

The G12 rule (DESIGN.md §3 "Row keys"; `.claude/rules/truth-keys.md`) is that a key does not change unless its meaning does. The combos are **new kinds of row**, so they have keys of their own and no old key is touched:

| kind | row | key | position in the key? | compared fields |
|---|---|---|---|---|
| `combo-flow` | one flow of a combo fixture | `lang`, `fixture`, `id` (`<flow id>--<ctx>`) | no | `flow`, `implicit`, `type`, `sink_type`, `func`, `source`, `sink`, `ctx`, `hops` (the positions in the hops are position fields: a change only of them is `moved`) |
| `combo-calls` | one call of a combo fixture | the **shape** `(lang, fixture, callee name, implicit, kind, via, via_entry, via_syntax)` and the rank by position, as `calls` | exact key yes | as `calls` |
| coverage | one cell | `id` = `<lang>-<fixture>@<ctx>` | no | `state`, `reason`, `reps`, `flow_rows`, `calls_rows` |

What makes them stable: the fixture id is the base row's (G12: stable), the context names are a closed list, the representative's flow id comes from `reps.json` (never recomputed, section 1.2). A base row that is renamed or split by a later key change (an entry of `release/key-changes.json`) would need the same entry for its combos; G13-TD makes `-check-keys` ask for it (a key lost from `combos/` whose fixture id the allow list covers for the base kinds is covered too).

How `truth-diff` handles them (G13-TD; the registry of G12 means a file and an `init()`, no change to the others):

- `harness/truthdiff/combos.go` registers `combo-flow` (reads `combos/*/truth/*.flow.jsonl`, key as above) and `combo-calls` (as `calls`, over `combos/*/truth/*.calls.jsonl`), and the coverage reader flattens the `combos` rows. They are in the summary table as their own rows, so a release shows "combo-flow" apart from "flow".
- **Reasons.** An added combo row is `added`. The structural rule of G12 would call it `new-syntax` (the fixture is not in old); G13-TD makes it `new-program` for the combo kinds and the `@` coverage ids, because they are new generated programs, not a new syntax. No `Truth-Reason:` trailer and no `reasons.json` entry is needed for it; a `fix` of a carrier that changes a verdict still gets `template-fix` from the title as in G12.
- **`-check-keys`** reads the old tag's `combos/` tree too: once a tag has combos, a lost key is an error unless allowed. For the first G13 release the old side has no `combos/` and the check passes.
- A new field (`ctx`, `hops`) in the row format is counted once per kind (G12, section 1.1), and the `type` default rule is not affected.

## 5. 0-5: The generator follow-ups held over from the G10 review

The three items are follow-ups of the review of PRs #357 and #374, read with `gh api`:

| item | where it came from | needed in G13? | decision |
|---|---|---|---|
| a placeholder that switches by type: **`{PARSE}`** | #357: the AdjacentStrings body of Dart picks the parse by `({ZERO} is int ? int.parse(q) : q) as {TYPE}`, a type test on a literal; "a per-variant body or a `{PARSE}` placeholder would read more plainly" | **No.** A combination reuses the base body unchanged; the carrier is typed by `{TYPE}` (`int`) or is generic, and it parses nothing. If a base body gets a `{PARSE}` later, the combination gets it for free, because the generator renders the same entry | not built for G13. It stays a follow-up of the base tables |
| **per-type bodies** | #374: the int helper of the Go ordering rows is an identity call (`return v`), and eq/ne hides `& 1` in the helper; "if the harness gets per-type bodies, put the int body back inline" | **No.** G13 is `int` only (question 3), so there is one body; and the carrier does not depend on the body | not built. If question 3 is answered "strings too", the carriers still need only `{TYPE}` in their declarations (the carrier's body is `return v` for both types) |
| a placeholder that **capitalises the first letter of a type name** (`flowKeyInt`, not `flowKeyint`) | #374: the helper names are made by pasting `{TYPE}` into a name | **Only for strings.** G13's `int` carriers have fixed names (`pass`, `Pass`, `PassF`); a per-type name would appear only if the strings were added, where Go and Dart non-generic carriers (`call`, `closure`, `iface`, `field`, `elem`, `file`, `pkg`) need one declaration per type | built **only** with question 3's "yes": one more replacement (`{TYPE_CAP}`) in `harness/gen/flow.go` next to `{TYPE}` (about 10 lines and a test). It changes `harness/gen`, which the Rust shared hash covers, so it is one more task of the serial chain (G13-STR, section 8) |

Not built: none of the three changes a base table or a row, which G13 does not touch.

## 6. 0-6: Numbers and time

### 6.1 What is measured today, and the per-unit costs derived from it

All from CI run **47769108039** (push of `1eb8fb45`, jobs from `gh run view --json jobs`, the whole run from `created` to `ci-ok`): the run is **3 min 56 s**; `dart` **3 min 16 s** (the longest), `go` **2 min 47 s**, `rust` **1 min 52 s** (a push to main: the full take); `changes` 18 s starts the run. The steps inside a job could not be read (logs are not readable from the sandbox); the take steps come from `docs/CI-TIME.md` (G10, run 47674181823): Go 36 s for 221 fixtures and 834 variants, Dart about 86 s for 250 and 1,133, Rust 83.4 s wall for 342 and 1,259 (summed build 303 s, run 26 s).

Two local runs on this Mac measure the per-fixture cost: `take-truth -lang go -only` of 34 fixtures took 5.1 s (0.15 s per fixture, CI: 0.16), and `-lang dart` of 18 fixtures 9.4 s (0.52 s per fixture with the start-up, CI: 0.34).

The cost model is `take = fixtures × b + variants × r`. `r` is the cost of one more variant of an existing fixture, taken from the G9 → G10 growth in `docs/CI-TIME.md` (string variants only: Go +392 variants +4 s, Dart +531 +18 s, Rust +582 +4 s of the 11 s), so **`r` is about 10 ms (Go), 34 ms (Dart), 7 ms (Rust)** per variant and then `b = (take − variants × r) / fixtures` is **0.125 s, 0.19 s and 0.22 s** per fixture.

### 6.2 The estimate for G13

| | Go | Dart | Rust |
|---|---:|---:|---:|
| fixtures | 166 | 214 | 237 |
| flow variants (rows) | 2,856 | 3,920 | 4,024 |
| flow rows (the truth) | 2,856 | 3,920 | 4,024 |
| calls rows, at least (one carrier edge for each of the 6 contexts with a call: `(E+I+C) × 6`) | 2,142 | 2,940 | 3,018 |
| cfg rows | 0 | 0 | 0 |
| `take-truth` (`fixtures × b + variants × r`) | 166×0.125 + 2,856×0.010 = **49 s** | 214×0.19 + 3,920×0.034 = **174 s** | 237×0.22 + 4,024×0.007 = **80 s**; **to 130 s** with a crate `ext` built per fixture (not measured: the build is 96% of the Rust take, and the second crate adds a rustc call) |
| `generate` + diff + check-grammar of the combos | 2 to 4 s | 2 to 4 s | 2 to 4 s |

The calls rows are a **lower bound**: they count the carrier edges only; the calls of the representatives' own code (helpers such as `flowPick`, implicit calls) are in the truth too and are known only when the first task runs (today's base calls truth is 264, 510 and 451 rows for 166, 215 and 237 fixtures, 1.6 to 2.4 a fixture, and a representative covers a part of a base fixture's calls). The size on disk, derived from today's average line (`cat truth/*/*.flow.jsonl`: 604,996 bytes in 3,240 lines, 187 bytes; calls: 165,706 bytes in 1,225 lines, 135 bytes) with about 200 bytes of `hops` added to a flow line: 10,800 × 390 + 8,100 × 135 is about **5.3 MB**, against 0.77 MB of flow and calls truth today.

The run costs of the check (4 source values, up to 8 decision sequences per variant) are inside `r`; the measured `r` already contains the check of a variant. The hops check (section 3.2) reads the calls file once per fixture: under 1 s in all.

### 6.3 The CI time

Today's jobs plus the take of the combos in the same job (the way every earlier stage did it):

| job | now | + combos | (plus the setup of the combos' own checks) |
|---|---:|---:|---|
| `go` | 2 min 47 s | **3 min 40 s** | |
| `dart` | 3 min 16 s | **about 6 min 10 s** | |
| `rust` (on main: full) | 1 min 52 s | **3 min 15 s to 4 min 10 s** | |
| **the whole run** | 3 min 56 s | **about 7 min** | the longest job decides |

**This is over the budget of 6 minutes** (the Dart job alone is about 6 min 10 s, and the whole run is 3 min 56 s + 2 min 54 s = about 6 min 50 s). So the work must be split, as the task says. Options:

| option | what | Dart job | whole run | cost |
|---|---|---:|---:|---|
| **A. A job of its own per language, in parallel** (recommended) | `combos-go`, `combos-dart`, `combos-rust` in `ci.yml`, each runs `scripts/ci/<lang>.sh combos` (generate + diff, take-truth of the combos, the checks) and `ci-ok` needs them | the existing `dart` job is unchanged, **3 min 16 s**; `combos-dart` 20 s + 15 s + 174 s + 10 s = **3 min 40 s** | **about 4 min 5 s** (the `changes` 18 s plus the longest job) | a change to `.github/workflows/` (the user's approval); 3 more runners in parallel |
| B. Changed fixtures on a PR, everything on main (as Rust does) | a hash per combo fixture and `-skip-unchanged` for the three languages | PR: small; main: about 6 min 10 s | PR fine, **main about 6 min 50 s** | does not fix main; every G13 PR changes the harness, so every PR takes everything (the shared hash moves) |
| C. Fewer contexts for Dart | 4 of 8 contexts in Dart: `take = 214×0.19 + 1,960×0.034 = 107 s` (5 contexts, 124 s, would still leave the whole run at about 6 min 5 s) | about 5 min 10 s | about 5 min 50 s | the budget is met by a rule that makes Dart different, against "same for the three languages" |

**Recommended: A.** It is the only option that keeps the whole CI near today's 4 minutes and needs no narrowing of the product. It is question 4. The scripts do the work (`scripts/ci/<lang>.sh combos` is a mode of the existing script; the existing steps and group names do not change), so only the three job blocks and the `needs` of `ci-ok` are in the workflow. If the user does not approve it, option C for Dart (4 contexts; and B on a PR) is the fallback, with the whole run about 5 min 50 s on main, and G13-CI-JOBS is dropped. No `fresh_process` row is used anywhere.

**Estimates are estimates**: the same as in G12-PLAN §6, they are derived from the model above, and G13-CHECK measures them on main (run time of each job, `take-truth` times with the existing `-timings` for Rust).

## 7. 0-7: Release cuts, and the first release body

### 7.1 The unit of a minor tag: one language

The ratchet of a user (rivus) is per language: its Go tests, its Dart tests and its Rust tests are separate, and a baseline is keyed `(lang, fixture, id)`. So the step by which the user widens a ratchet is a language. **One minor tag per language**, each with all 8 contexts:

| release | contents | the tasks it holds |
|---|---|---|
| R0 (patch or none) | the tools: `harness/combos`, truth-diff kinds, runtime changes, CI jobs; no truth | G13-CORE, G13-TD, G13-TRUTH-GO, G13-CI-JOBS, G13-TRUTH-DART, G13-TRUTH-RUST |
| R1 minor | `combos/go`: 8 contexts, 2,856 flow rows | G13-GO-1, G13-GO-2, and the Go cells of G13-COV |
| R2 minor | `combos/dart`: 3,920 flow rows | G13-DART-1, G13-DART-2 |
| R3 minor | `combos/rust`: 4,024 flow rows | G13-RUST-1, G13-RUST-2 |

Why not one release per context: a context is 357 to 503 rows per language, which would be 24 releases (8 contexts × 3 languages), or 8 releases that each move all three languages' baselines; and a user does not widen a ratchet by "the closure context in some languages" unless it is done language by language anyway. Why not one release for everything: a user gets 10,800 new rows at once and cannot see which language moved their baseline. The release of a language is cut by the operator merging the release PR after that language's last task (the order of the tasks of section 8 makes the cuts possible: no task of a language is left half-done in a release PR that also holds another language's).

**Labels.** A PR that adds or changes combo truth, or the coverage rows of `combos`, is `feat:` and gets the `minor` label (`feature` for `release.yml`); the tool PRs (`harness/combos`, `truthdiff`, `harness/truth`, `rt`, `scripts/ci`, `.github/workflows`) leave the truth byte-identical and get **no** `minor` label, whatever the `pr` skill says; the docs PRs get none; **no PR gets `major`**, and no text proposes one. The release-PR check of G12 (`scripts/ci/release-version.sh`) enforces it both ways: it fails a patch release that has a truth change and a minor release that has none. It needs `truth-diff` to see the combos, which is why G13-TD is before the first truth task (section 8): without the kinds, R1 would look like "no change" and be a patch.

### 7.2 Keeping the first G13 release body readable (the G12 check, follow-up 6)

G12 left it open that the v0.3.0 body was 119,320 characters, near GitHub's 125,000, "even after trimming", and that G13 adds many rows. What is on main now is different (#463, `scripts/release-notes.sh`): **the body keeps the summary only**, the per-row lists are in the report's `-max-bytes 1` form (each group keeps its heading, the per-language counts and the pointer), and v0.5.1's body is **4,575 characters**. The 119 KB of v0.3.0 is the old form with row lists; it has 149 headings, and a heading is a group of `(kind, reason, PR)`, not a fixture. So the size of a body grows with the number of **(kind, reason, PR) groups**, not with the 10,800 rows. For a G13 language release: 2 combo kinds (`combo-flow`, `combo-calls`) plus the coverage rows, each in the groups of the 2 or 3 truth PRs, about 8 groups, 150 to 300 characters each with the per-context counts: **2 to 3 KB added**, about 8 KB for the body.

Two things keep it readable, both in G13-TD (code and test), neither in a workflow:

1. The report counts a combo group **per context** inside the group (8 lines at most: `closure: 357 rows`), so the first lines say which context a PR added; the heading lists the reason `new-program`.
2. A test renders a synthetic G13 report (3 languages × 2 kinds × 8 contexts × 5 PRs, every group "added") and fails if the body block is longer than **20,000 characters** or if the summary table or the reasons are cut. Not measured on a real release yet; **who checks: the operator, at R1 and again at R3**, by running `scripts/release-notes.sh <tag>` locally before merging the release PR (the same check as G12's item 6) and reading the body once published; G13-CHECK records the sizes.

## 8. 0-8: Task list and dependencies

One task = one PR of about 200 code lines (tests, docs and generated files not counted). No stack is needed: no task needs the code of another before it merges, and every task is under the size. A truth-changing task's generated files are counted as such.

**The ordering rules this plan keeps.**

- **`harness/truth`.** Any change to the Go files of `harness/truth` or the packages it imports (`harness/gen`, `harness/wrap`, `harness/table`, `harness/rt/*`, `harness/coverage` if imported) changes the Rust shared input hash, and every Rust fixture's truth is then retaken. So one task at a time changes them, in a chain: **G13-TRUTH-GO → G13-TRUTH-DART → G13-TRUTH-RUST** (and G13-STR, if asked). The generator `harness/combos`, `harness/truthdiff`, `harness/coverage` (if it is not imported by `truth`; it is imported by `truthdiff`, not by `truth`; the first task checks with `go list -deps`, as `TestRustTakeGoFilesAreListed` does), `scripts/` and `docs/` are outside the hash.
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

Three developers fit in every wave but wave 4 and 5 (two and one): wave 0 has three independent tasks; the chain of the truth tasks is the longest path (waves 0, 1, 2), then the per-language pairs go in parallel.

| task | title | depends on | size (code) | label | notes |
|---|---|---|---:|---|---|
| G13-CORE | `feat(combos): the representative rule, reps.json and the generator core` | none | ~200 | none | new package `harness/combos` (not imported by `harness/truth`), `gen-combos` command, the rule of 1.2, `reps.json` for the 3 languages (generated), the carrier table format, `check-grammar` rows for the checks of 1.2; no carrier yet, so no fixture and no truth |
| G13-TD | `feat(truthdiff): combo-flow, combo-calls and combo coverage rows` | none (the layout of 2.3 is fixed by this plan) | ~150 | none | section 4.2 and 7.2: the kinds, `new-program`, the `-check-keys` reading, the 20,000-character test; empty trees give no change |
| G13-TRUTH-GO | `feat(truth): take-truth of a combos set, calls from the flow runs (Go)` | none (needs only the layout) | ~180 | none | **changes `harness/truth` (serial)**: a `-set combos` root for `take-truth` and `check-grammar`, the call log kept by `rt.RunFlows` per variant, the hop check of 3.2; Go only; tested on a hand-made fixture in `testdata`, no committed combo yet |
| G13-GO-1 | `feat(combos): Go, six in-file contexts` | CORE, TD, TRUTH-GO | ~160 + generated | **minor** | carriers `call`, `closure`, `iface`, `field`, `elem`, `generic` (`templates/go/combos`); `combos/go` fixtures and truth (about 166 fixtures); `scripts/ci/go.sh` gains the group "Check the combos" (generate + diff, `take-truth -set combos`, diff) — the Go job takes it (+49 s fits); the PR body states the measured take time |
| G13-CI-JOBS | `ci: combos jobs per language` | CORE | ~40 (YAML) | none | **needs the user's approval** (`.github/workflows/ci.yml`): `combos-go`, `combos-dart`, `combos-rust`, `ci-ok` needs them; `scripts/ci/<lang>.sh combos` as a mode (the Go step of GO-1 moves into it); `jactionlint` clean. Only if question 4 is "yes" |
| G13-TRUTH-DART | `feat(truth): combos for Dart (calls from the flow runs, wrapping of other files)` | TRUTH-GO | ~200 | none | **changes `harness/truth` and `harness/wrap` (serial)**: `--flows` keeps the call log; the wrapper handles a `part` file and a library of the fixture (today only `fixture.dart`) |
| G13-GO-2 | `feat(combos): Go, the file and pkg contexts` | GO-1 | ~100 + generated | **minor** | `carrier.go`, `carrier/carrier.go`; the PR says whether the `//file:` mechanism takes a file of the package root as the sketch says |
| G13-DART-1 | `feat(combos): Dart, six in-file contexts` | TRUTH-DART, CI-JOBS (or its answer), CORE, TD | ~160 + generated | **minor** | as GO-1 for Dart; the take (+174 s) is in `combos-dart` |
| G13-TRUTH-RUST | `feat(truth): combos for Rust (calls from the flow runs, other files and the ext crate)` | TRUTH-DART | ~200 | none | **changes `harness/truth`, `harness/rt/rust`, `harness/wrap` (serial)**: the shared hash moves once; `-arch-only` retakes the ~28 `arch` rows (the existing step of `rust.sh`) and the PR says so |
| G13-COV | `feat(coverage): the Contexts section, coverage.json combos, the site matrix` | GO-1 | ~200 | **minor** (adds coverage rows for Go; the Dart and Rust cells appear in their own PRs) | section 4.1; golden tests with `harness/coverage/testdata` |
| G13-DART-2 | `feat(combos): Dart, the file and pkg contexts` | DART-1 | ~100 + generated | **minor** | `part` file and `carrier/carrier.dart` |
| G13-RUST-1 | `feat(combos): Rust, six in-file contexts` | TRUTH-RUST, CI-JOBS, CORE, TD | ~160 + generated | **minor** | as GO-1 for Rust; the shared hash is already moved by TRUTH-RUST, so this PR retakes only its fixtures in PR mode |
| G13-RUST-2 | `feat(combos): Rust, the file and pkg contexts` | RUST-1 | ~100 + generated | **minor** | `#[path]` module and the `ext` crate |
| G13-STR (optional) | `feat(gen): {TYPE_CAP}` and string combos | the user's answer to question 3 | ~120 | none (the combos it adds are `minor` in their own PRs) | **changes `harness/gen` (serial, after TRUTH-RUST)**; only if question 3 is "yes"; adds 3 more tasks of the same size per language (the strings roughly double the rows: not planned here) |
| G13-DOC | `docs: combos in DESIGN.md (§5b), README, SCALE-style usage` | COV, GO-2, DART-2 | docs | none | DESIGN.md "Combos (G13)": the rule, the tree, the row format, the kinds; README "Using a version": what a combo row is and how to widen a ratchet; no code |
| G13-CHECK | `docs: G13 check` | all | docs | none | the closing task, below |

**Task bodies (what each must do beyond its title; what it must not do).**

- **G13-CORE.** `harness/combos`: `Reps(lang, root) → map[fixture]Rep` as 1.2 (reads `templates/<lang>/meaning` through `harness/table` and `truth/<lang>/*.flow.jsonl`), `reps.json` writer and checker (a recorded entry is never recomputed; checks of 1.2), `Context` list and the carrier-template loader (`templates/<lang>/combos/<ctx>.tmpl`, `{TYPE}`, the position markers `{@arg}` ... of 3.2), the command `gen-combos -lang L` (writes `reps.json` only until a carrier exists), tests: the counts of section 1 for the three languages (191/276/266 representatives, 166/214/237 fixtures) as the golden, stability (a flow added to a base row does not change an entry), a row without `int` control is an error. Does not render any fixture.
- **G13-TD.** As 4.2 and 7.2. Tests: an empty `combos/` on both sides is no change; a combo row added is `added`, `new-program`; a moved hop is `moved`; `-check-keys` fails on a lost key and passes with an allow entry; the 20,000-character test; the digest of a kind that has no rows is stable.
- **G13-TRUTH-\*.** As 3.1 and 3.2: where the flow runs keep the call log (Go `rt.RunFlows`, Dart `--flows`, Rust `rt::driver_flows`), the write of `combos/<lang>/truth/<id>.calls.jsonl`, the hop check, the `-set combos` root. Each also states in its PR the effect on the Rust shared hash and on the Rust job (TRUTH-GO and TRUTH-DART change it, TRUTH-RUST too: three retakes of every Rust fixture, each a full take of 84 s on main and in PR mode; known and accepted by the plan). Each must leave `truth/`, `fixtures/` and `perf/` byte-identical (`generate` and `take-truth` diff clean).
- **G13-\*-1 / -2.** Carriers as 2.2, the generated tree, the CI step of the language; the PR's `## Testing` says that the check by running passed for all rows and gives the measured `take-truth` time against the estimate of 6.2; a pair that failed the check is reported, not hidden (1.2). They change `templates/<lang>/combos/`, `combos/<lang>/` and `scripts/ci/<lang>.sh` and nothing else.
- **G13-CHECK** (docs only, like the G10, G11 and G12 checks; on main with everything merged): writes "G13 check" in DESIGN.md §10. It records each condition of the goal with its evidence: **0** a combination rule and its counts (the table of 1.2 recomputed from the committed `reps.json`, `check-grammar` passing, the same number of rows as the plan or the difference explained); **1** every context in every language has fixtures and truth (a matrix from `coverage.json`'s `combos`, no `todo` cell, every `n/a` with its reason), and the run check passes for every row; **2** the truth: flow rows with `ctx` and `hops`, calls rows taken by running, no hand-written row (the commands that show it), implicit calls present (count of implicit rows of the representatives against the base), and "G13 only adds": `truth-diff` from the last pre-G13 tag to main shows no change of an old kind (`moved`, `verdict`, `fields`, `removed` all 0 for the six old kinds); **3** the coverage table and the keys: the `combos` section, `-check-keys` against the first G13 tag; **4** the time and the releases: CI time per job on main against 6.2 and 6.3, the three release bodies' sizes against 7.2 (the operator's check), the labels used (no `major`), the follow-ups of the review of the plan, and the `check-scale` hint still held. It changes nothing to make a condition hold; what is wrong is a follow-up item.

## 9. Questions for the user

Each has a recommendation; the plan is written for the recommended answer.

1. **The contexts (section 0, 2.2).** The 8 of the task, all kept. Add a ninth `ref` (a value written through a pointer or `&mut`; out-parameters; Dart has none and it would be `n/a: no references` there) now or later? **Recommended: later**, as a follow-up goal; G13 is already 10,800 rows, `ref` is about 860 more rows (Go 357, Rust 503) and a context only two languages have.
2. **The narrowing rule (section 1.2).** The representative rule (first explicit and first implicit positive `int` flow of each row, plus `ctrl-1`; 10,800 rows) or every positive `int` flow (15,072 rows: 10,136 positives + 4,936 controls, +40% variants, Dart take +70 s)? **Recommended: the representative rule**; it keeps the explicit/implicit distinction and the repeat count is bounded.
3. **The type (section 5).** `int` only, or `int` and `string`? Strings double the positive rows (16,808 positive rows against 10,136) and need `{TYPE_CAP}` and carriers per type in the non-generic contexts; the context behaviour does not depend on the type. **Recommended: `int` only**; the string axis is G10's and can come later by the same rule (`E`/`I` of the `string` flows), as G13-STR.
4. **The CI split (section 6.3).** May `.github/workflows/ci.yml` get three parallel jobs `combos-go`, `combos-dart`, `combos-rust` (G13-CI-JOBS)? Without them the whole run on main would be about 7 minutes (over the 6 of the budget). **Recommended: yes** (whole run about 4 min 5 s). If no: Dart gets 4 contexts and the run is about 5 min 50 s, a rule that differs by language.
5. **The release unit (section 7.1).** One minor release per language (R1 Go, R2 Dart, R3 Rust) or one per context, or a single release? **Recommended: per language.**
6. **Nesting (section 2.4).** Not in G13. Do you want a later goal with a fixed list of context pairs (for example 8 pairs: a field in a closure, an element in an interface method ...)? If so, the pairs are a short table you decide. **Recommended: decide after G13's numbers are in**; the plan does not prepare for it beyond keeping context names stable.
7. **The tree (section 2.3).** `combos/<lang>/` at the top, outside `fixtures/` and `truth/` (so no existing file or check is touched), instead of new directories inside `fixtures/<lang>` and `truth/<lang>`. **Recommended: `combos/`**, as `perf/` is.
8. **Where the source enters (section 2.1).** The carrier wraps the source (`s := source(); cv := pass(s)`), so the variant's own syntax runs after the context; the flow's `source` position is the hoisted line, not inside the row's syntax. The other direction (carry the value *out* of the variant to the sink) is not made; a variant's sink is always the base one. **Recommended: keep it this way**; it needs no change to any base body, and the base flows already test the syntax end of the path.

Not asked, decided here and open to the user's veto: no cfg truth for combos (3.1); no `kill` control per carrier (3.2); the fixture is one per base row, with all 8 contexts in it (not one per pair: 4,944 fixtures would be 4 to 9 times the number of today's builds, which is the main cost of a take); `n/a` cells are expected to be none.

## 10. What this plan leaves out

- Implementing anything; any change to `DESIGN.md`, templates, fixtures, truth, perf, harness, CI or `.github/`.
- The `check-scale` toolchain-mismatch hint (held by the user); changes to `.github/ghmint/`, rulesets or repository settings.
- A `kill` control per context, the `ref` context, nested contexts, `string` combos (all questions above).
- A tool adapter or comparison (`harness compare`): G13 makes the rows a user can score against; scoring is the user's.
- Measurements that cannot be taken before the code exists: the real calls row count (6.2 is a lower bound), the real `take-truth` time (6.2 is derived from per-unit costs), and the real release body size (7.2). G13-CHECK takes them.
