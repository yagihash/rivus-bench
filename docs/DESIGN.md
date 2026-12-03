# rivus-bench: stage 1 design

This is the design for the first goal of rivus-bench: a coverage table of syntax kinds for Go, Dart and Rust, a fixture for each kind, and ground truth taken by running the fixtures. It contains no code. Stage 2 and later start after this is reviewed.

Decisions that need the user are collected in [§9](#9-decisions-needed-from-the-user).

## 0. Versions checked

All claims below were checked (or are marked "not checked") against:

| Tool | Version |
|---|---|
| Go | go1.27.4 darwin/arm64 |
| Dart | 3.14.1 (stable) |
| Rust | rustc / cargo 1.100.0 (stable). `rust-docs` component installed. |

Experiments (throwaway, not committed): enumerating `go/ast` with `go/types`; listing the Rust Reference grammar in the `rust-docs` component; trying `dart pub get` for `analyzer`.
The last one failed in the agent sandbox (`Got TLS error trying to find package analyzer at https://pub.dev`), so **the Dart numbers below are estimates that were not checked**. CI on GitHub Actions can reach pub.dev.

## 1. Syntax kinds

Principle: every language gets one small *lister* that prints the kinds the toolchain knows, one per line, sorted, into `grammar/<lang>/kinds.txt` (committed). The *table* (`templates/<lang>/table.*`, see §4) has a row for each kind or for each split of a kind. A test fails if a listed kind has no row, or a row names a kind that is no longer listed.

A kind with several meanings is split by hand in the table: `kind` → `kind#variant`. The table records the split and the reason. A kind that is not split has one row with variant `-`. The lister output is the source of truth for kind names; the split is the only human input, and it is written once.

### 1.1 Go: `go/ast` (stdlib only)

**How.** A Go program imports `go/ast` through `go/importer` (`"source"` compiler) and `go/types`, and lists every exported struct type in the package that has a `Pos()` method (that is, implements `ast.Node`). Checked: this gives **59 types** on go1.27.4. Not syntax a user writes, and recorded as `n/a` with reason by the table: `Comment`, `CommentGroup`, `Directive`, `DirectiveArg`, `File`, `Package`, `Object`, `BadDecl`, `BadExpr`, `BadStmt` (the parser's error nodes), and `FieldList`/`Field` (parts of other kinds, covered by the kinds that contain them: struct types, signatures).

This avoids parsing `go/ast` source and does not depend on anything outside the stdlib. It follows the toolchain: a new node in `go/ast` appears in the list automatically.

**Splits** (the table records each): `BinaryExpr` by operator class (arithmetic, comparison, short-circuit `&&` / `||`, shift, string `+`); `UnaryExpr` (`&x`, `<-ch`, `-x`/`!x`/`^x`); `CallExpr` (function, method, interface method, func value / closure, builtin, type conversion, generic instantiation, `defer`/`go` operand); `RangeStmt` by ranged type (slice, array, pointer to array, string, map, channel, integer, `func` iterator); `AssignStmt` (`=`, `:=`, `op=`, tuple assignment, comma-ok forms); `BranchStmt` (`break`, `continue`, `goto`, `fallthrough`, each with and without label); `CaseClause` (expression switch / type switch); `CommClause` (send / receive / default); `GenDecl` (`var`, `const` with `iota`, `type`, `import`); `FuncDecl` (function / method / `init`); `SelectorExpr` (field, method value, method expression, promoted through embedding, package qualifier); `TypeSpec` (definition, alias, generic); `IndexExpr` (array/slice/map/string, generic instantiation); `IncDecStmt`; `TypeAssertExpr` (single value, comma-ok).

**Estimate.** About 50 syntax kinds → **~100–120 rows**; about 70 are `template`, the rest `n/a` (type expressions, imports, comments, parser-error nodes, etc.).

### 1.2 Dart: analyzer `AstVisitor`

**How.** The `AstVisitor` class in `package:analyzer` has one `visitXxx` method per concrete node type. `dart:mirrors` cannot be used to list them (it is not available in AOT, and the Dart VM's mirrors are not a stable base for tooling), so the lister reads the class instead. Two ways, both needing the `analyzer` dependency anyway:

1. (**Recommended**) Parse `lib/dart/ast/visitor.dart` of the pinned `analyzer` package (in the pub cache after `dart pub get`) with the analyzer's own `parseFile` and list the methods of `abstract class AstVisitor<R>`. Mechanical; uses nothing but the dependency.
2. Count the node classes (`AstNode` subtypes) in `ast.dart` instead. More work, same dependency; no advantage.

**Dependency (user decides).** The only way to get the *analyzer's* kind list is `package:analyzer`. Note: the analyzer version is not the SDK version. `dart pub` resolves a version that supports SDK 3.14; `pubspec.lock` is committed, so the list changes only when someone bumps it. A new SDK that adds syntax is noticed when the analyzer is bumped, not when the SDK is. Alternatives without the dependency, all worse:

- (a) Use `dart analyze`/`dart format` as an oracle: they do not print the AST.
- (b) Derive the kinds from the Dart language specification's grammar: it is not the toolchain and is not in the SDK; it is third-party text.
- (c) Hand-written list: breaks the principle.

So the proposal is: add `analyzer` (dev-time only, used by `grammar/dart/` and nothing else). Fixtures and the harness need only the SDK.

**Splits**: `ForStatement`/`ForElement` by `ForParts` (`for(;;)`, `for-in`, `for` with patterns), `await for`; `SwitchStatement` / `SwitchExpression` / `SwitchPatternCase` / old-style `case` with `continue label`; `IfStatement` / `IfElement` with `case`; `MethodInvocation` (function, method, `?.`, cascade section, `call()` object, implicit `.call`); `PropertyAccess` (getter, `?.`, setter side); `AssignmentExpression` (`=`, `??=`, compound, to property/index/setter); `FunctionExpressionInvocation`; `ConstructorDeclaration` (generative, factory, redirecting factory, const, initializer-list forms, super parameters); `MethodDeclaration` (method, getter, setter, operator); `MixinDeclaration`, `ExtensionDeclaration`, `ExtensionTypeDeclaration`; patterns (one row each: list, map, record, object, relational, cast, null-check, null-assert, logical-or/and, constant, variable, wildcard); `FunctionBody` (sync, `async`, `async*`, `sync*`).

**Estimate** (not checked here): the visitor has roughly 170–190 methods. About 60 are declarations, types, directives, comments, annotations and literal parts that are `n/a`; about 110 become one or more rows → **~220–260 rows**.

### 1.3 Rust: the Rust Reference grammar shipped with the toolchain

The task suggests rustc AST kinds or `syn`. Neither is a good fit on stable:

| Option | Mechanical? | Stable? | Dependency | Notes |
|---|---|---|---|---|
| **A. The Rust Reference grammar in the `rust-docs` rustup component** | yes | yes | none | Checked: `share/doc/rust/html/reference/*.html` of 1.100.0 has 286 distinct `id="grammar-…"` productions; 237 in the chapters of interest (expressions 70, patterns 29, items ~50, attributes 12, macros 17, types ~20, paths 17, bounds 9, statements 3). Versioned with the toolchain (`crates1.100.0.js` sits beside it). It is documentation, not the compiler: the grammar may lag behind rustc by a release. |
| B. rustc's `ast::ExprKind` etc. via `rustc_private` / `-Zunpretty` | yes | **no** (nightly) | none | Nightly-only. A nightly lister is possible (nightly 2026-11-15 is installed here) but the project's rule is that the *fixtures* stay stable, and CI would need a second toolchain. Possible as a cross-check only. |
| C. `syn`'s enums (`Expr`, `Pat`, `Item`, `Stmt`, `Type`) | yes, by parsing syn's source with syn | yes | **syn** (+ `proc-macro2`, `quote`, `unicode-ident`) | A third-party grammar of its own; lags new syntax too; the list is not "from the toolchain". Adds a build/run dependency to a repository that has none. |

**Proposal: A, with no dependency.** The lister (a Go program, stdlib `regexp`/`os`) walks the Reference chapters and prints each production id as `Chapter.Production`. `rustup component add rust-docs` is part of the default profile on GitHub's runners; CI pins the toolchain by version. If the user prefers the compiler's own list, B can be added later as a cross-check without changing anything else. (A and C could also both be used and compared; I do not recommend that for stage 2.)

Weakness to know: Reference productions are not one-to-one with rustc kinds (for example `IfExpression` covers `if`, `if let` and let-chains; `ArithmeticOrLogicalExpression` is one production for 10 operators). That is what the *split* is for, and it is the reason the table records the split by hand. Macros are covered as: `macro_rules!` definition, invocation (statement / expression / item position), plus a few std macros (`println!`, `vec!`, `assert!`, `panic!`, `matches!`, `format!`) that are not syntax but whose expansions have control flow and implicit calls (`Display::fmt`). They are not produced by the lister, so they live in a hand-written section of the table with `source: std-macro` — a deviation from "no human picks them" that I think is necessary; to be decided (§9).

**Splits**: loops (`loop` with value / `while` / `while let` / `for` / labeled); `if` (plain / `if let` / let-chain / `let else` is a statement); `match` (guard, `@` binding, or-pattern, range pattern); `OperatorExpression` by operator (arithmetic traits, comparison traits, lazy boolean, `?` on `Result` / `Option`, deref `*` with `Deref`, borrow, cast `as`); closures by capture (`Fn`/`FnMut`/`FnOnce`, `move`); calls (function, method, trait method, trait object `dyn`, generic, closure call, associated function, UFCS path); `async` block, `.await`; `unsafe`/`const` blocks; items (`fn`, `struct`, `enum`, `impl`, `trait`, `impl Drop`, `const`, `static`, `mod`, `use`, `type`, `union`, `extern`); `impl Trait` in argument / return position.

**Estimate**: ~237 productions, of which ~110 are in the lexical/types/paths/visibility/attribute/generics/`use` area and `n/a`; ~125 syntax-bearing productions → **~160–200 rows**.

### 1.4 Total

~500 rows. Template count at the end of the first goal: **~330**. This is a lot of per-kind work and is the main risk of the first goal (§8).

## 2. Marks, `d()` and call observation

### 2.1 Common mechanism

A fixture is a generated source file with:

- `fn t(n)`: appends `n` to the current run's mark list.
- `fn d() -> bool`: the next decision.
- a function `fixture()` containing the code under test.

Language-specific runtime files (`harness/rt/<lang>`, generated once from a template, committed) define `t`, `d`, `p` (probe, §2.3), and a **driver `main`** that runs all decision sequences **in one process**:

```
explore(prefix = []):
    run fixture() with d() answering prefix[i] for i < len(prefix), and false afterwards
    record the marks, the calls and the number of d() calls n actually made
    answered = prefix padded with false up to length n    # what the run really answered
    for i in len(prefix) .. n-1:           # decisions answered by default
        explore(answered[:i] + [true])
```

(Example: `prefix = []`, `n = 3` gives `answered = [F,F,F]` and the children `[T]`, `[F,T]`, `[F,F,T]`.) This is a depth-first walk of the decision tree; every leaf is one run. The default answer is `false`, so the walk always terminates if every loop is bounded. The depth bound is set in the template, not in the runtime: a loop template reads `for n := 0; n < 2 && d(); n++`, so each loop iterates at most twice (the bound `K=2` is a constant in the table). The limit for one fixture is **6 `d()` calls** per run; the generator checks it statically on the template and the driver also aborts with an error above 8. The exploring in-process approach avoids a process start for each of up to 2^6 sequences (a Dart VM start is ~0.3 s; 64 × 300 fixtures would be ~100 minutes).

**Isolation.** Between runs the driver clears the marks and the call log. Fixtures that depend on process-level state (Go `init` order, package-level initialization, Dart `late` top-level / static initializers, Rust `static` lazy state) set `fresh_process: true` in the table and the driver is started per sequence for them (given as `--seq 1,0,1` instead of the in-process walk). The number of such fixtures is small; the cost is bounded.

**Non-determinism.** Fixtures never contain map iteration (Go, Rust `HashMap`), `select` with several ready cases, goroutines / isolates / threads that run concurrently without synchronization, or `Future` completion races. Where a kind requires concurrency (Go `go`, `select`, channel send/recv; Dart `Isolate`, `Future`, `Stream`; Rust `thread::spawn`, `async` executors) the template either (a) forces one ordering with synchronization the template owns (unbuffered channel hand-off, `await` of the only pending future, `join` immediately after spawn) and `t()` is only called in the part whose order is forced, or (b) is marked `n/a` with the reason "order not decided by the language" for the part that is not (for example: which of two ready `select` cases is taken is *random by specification*, so the row is "template" only for the one-ready-case form and the `default` form). Truth for concurrency rows records `order: forced` in its metadata so that a later tool comparison can tell that apart.

### 2.2 How `d()` gets the sequence

Per language, a global (`var`/top-level/`static`) holds the current prefix and a cursor. `d()` returns `prefix[cursor++]` if `cursor < len`, otherwise `false`, and counts the call. No environment variable, file or process argument is needed for the in-process walk. For `fresh_process` fixtures, the sequence is passed as the first argument (`--seq 1,0,1`).

- **Go**: package `rt`, `var seq []bool; var cur int`. Marks `rt.T(n)`. Panics from the fixture are recovered by the driver and recorded as the end of the run (`end: "panic"`), so a sequence that panics is still a sequence.
- **Dart**: library `rt.dart`, top-level state. Uncaught exceptions are caught in the driver with `runZonedGuarded` and recorded as `end: "throw"`. `async` fixtures: the driver `await`s the fixture's returned `Future`.
- **Rust**: `rt.rs` with `thread_local!` state (`Cell`/`RefCell`); the driver wraps each run in `std::panic::catch_unwind` (panic hook silenced, and the hook installed *by the driver*, not by fixtures). Release/debug: the fixtures are compiled in **debug** (`panic = "unwind"`, no inlining, debug info on) so that the probes see real frames.

### 2.3 Observing calls, implicit ones included

The requirement is: call site position → called function, **including implicit calls**, taken by running.

**Mechanism (all three languages): a probe `p("callee-id")` as the first statement of every function defined in the fixture.** The generator writes the probe; the callee-id is generated from the declaration (`<file>:<line>:<col> Name`). On entry the probe captures the caller's frame (the position of the instruction that called us) and appends `(site, callee)` to the call log. No change is made to the code under test other than the probe, so implicit calls (which the runtime makes, not the source) are seen exactly where the runtime makes them.

- **Go**: `runtime.Caller(2)` inside `rt.P` gives the caller file and **line** (Go does not report columns). The generator puts at most one call per source line in the fixtures, so the line is enough; the truth stores the line and a `col` of 0 and the harness then re-derives the column from the AST (using the `go/ast` position of the one call or the implicit-call construct on that line). `defer`red calls and method values called by the runtime report the line of the function exit/closing brace (Go sets that for deferred calls on return), and range-over-func yield calls report the loop line. These are recorded as the runtime reports them and tagged `implicit` (the harness checks that no call expression on the reported line names the callee).
- **Dart**: `StackTrace.current` parsed with a regular expression: Dart stack frames contain `file:line:col`, both for explicit and implicit calls (`late` initializer, getter, `toString()` in interpolation, `call()`, `async` resumption points). The probe in an `async` function reports the resumption frame; the truth contains the entry call only.
- **Rust**: `std::backtrace::Backtrace::force_capture()` (stable) with debug info. Frames give symbol and `file:line:col` in debug builds. Frames for `drop_in_place`, `core::ops::deref::Deref::deref` etc. show the implicit call; the harness takes the first frame that belongs to the fixture crate as the call site (so `Drop::drop` called from compiler glue is attributed to the fixture line that ends the scope; closures called by `Iterator::map` inside std are attributed to the std frame and tagged `via: "std"`, with the last fixture frame as the `site`). `#[track_caller]` is *not* used: it does not apply to the implicit calls.

**Calls made from inside the standard library (all three languages).** The probe does not take the immediate caller when that frame is outside the fixture (`fmt` calling `String()`, `sort` calling `Less`, `errors` calling `Is`/`Unwrap`, `slices.SortFunc` calling a closure; Dart `List.sort` comparators, `Iterable.map`, `Future.then` callbacks run from `dart:core`/`dart:async`; Rust as above). It walks up the stack to the **first frame whose file is the fixture file** and uses that as the `site`, and the record gets `via: "std"`. Go uses `runtime.Callers` + `runtime.CallersFrames` for this (not `runtime.Caller(2)`), Dart parses all frames of `StackTrace.current`. If the immediate caller is already in the fixture, `via` is absent. Positions in the truth are therefore always fixture positions, never GOROOT/SDK paths.

**Classifying implicit.** A call is `implicit: true` when the call-site position holds no call expression for that callee: the harness checks with the language's parser (Go: `go/ast`; Dart and Rust: the position must not be the start of a call/method-call node — the harness gets this from the row's template metadata, which says which construct produces the implicit call, rather than parsing again). For the first goal the classification comes from the **template row**: each row lists `implicit_calls: [...]` that the template is built to trigger, and the harness **fails** if the run does not observe each of them (this is the "truth is taken by running" check: it is a test of the template, not a written truth).

**Open risks** (also in §8): Go has no column; Rust backtrace symbolization needs debug info and its text format is not a stable API (I would parse it with the structured `Backtrace::frames()` only when that is stable; today the `Display` text is the only stable form, and the harness depends on its `at file:line:col` lines); inlined frames in Rust are visible only without optimization.

### 2.4 Control flow (CFG) truth

Per fixture function: the set of mark sequences over all explored decision sequences. A decision sequence that cannot happen (`d()` answers beyond the last call) is not part of the truth because the walk only extends sequences when a `d()` call was made. Equal mark sequences from different decision sequences are merged (`seqs` is a set, sorted).

`assert` (Dart): truth is taken with `--enable-asserts` (the analyzer-style view, where `assert` is a branch to a throw); both modes are recorded when they differ: `modes: {asserts: [...], no_asserts: [...]}`. Decision (recommended): asserts on is the *primary* truth, and the row records both.

## 3. The truth format

Tool-independent **JSON Lines** (one object per line, keys sorted, `\n` line ends, no whitespace, UTF-8). One truth directory per language, one file per fixture and kind of truth:

```
truth/<lang>/<fixture-id>.cfg.jsonl
truth/<lang>/<fixture-id>.calls.jsonl
truth/<lang>/<fixture-id>.flow.jsonl
truth/<lang>/_meta.json
```

`<fixture-id>` is `<kind>--<variant>` normalized to `[a-z0-9-]` (e.g. `RangeStmt--map`).

**`_meta.json`** — the toolchain and generator versions, so a diff caused by an upgrade is visible:

```json
{"schema":1,"lang":"go","toolchain":"go1.27.4","goos":"darwin","goarch":"arm64","asserts":null,"k_loop_bound":2,"max_d":6}
```

(`goos/goarch`: truth is expected to be the same on the CI platform; the CI check catches it if not.)

**`*.cfg.jsonl`** — one line per function observed:

```json
{"fixture":"TypeSwitchStmt--basic","func":"fixture.go:12:6 f","seqs":[[1,2,5],[1,3,5]],"ends":["return","return"],"d":[[false],[true]]}
```

`seqs` is the marks of each distinct execution, `d` the decision sequences that produced each (for debugging; sorted, not part of the comparison), `ends` the way it ended (`return`, `panic`, `throw`).

**`*.calls.jsonl`** — one line per distinct `(site, callee)`:

```json
{"callee":"fixture.go:20:6 g","implicit":true,"kind":"defer","site":"fixture.go:14:2"}
{"callee":"fixture.go:30:6 T.String","implicit":true,"kind":"tostring","site":"fixture.go:41:2","via":"std"}
```

`kind` is the template's tag for an implicit call (`defer`, `drop`, `deref`, `tostring`, `getter`, `late-init`, `from-conv`, `yield`, …), absent for explicit calls. `via` is `"std"` when the immediate caller is in the standard library and `site` is the nearest fixture frame (§2.3), absent otherwise. Positions are `file:line:col` relative to the fixture file; col is `0` where the language cannot give it (Go).

**`*.flow.jsonl`** — value flow, generated from the meaning table (§4): one line per `(source, sink)` pair of the fixture:

```json
{"fixture":"IfStmt--basic","flow":true,"id":"if-then-assign","implicit":false,"sink":"fixture.go:10:7","source":"fixture.go:8:9"}
{"fixture":"IfStmt--basic","flow":false,"id":"if-control","implicit":false,"sink":"fixture.go:16:7","source":"fixture.go:8:9"}
```

`flow:false` lines are the *controls*. `implicit:true` marks flows through control dependence (they stay in the truth; a tool may choose not to track them, but the comparison then reports the miss, it does not drop the line).

Properties required by goal 4: sorted lines; no timestamps; positions only from the fixture; no absolute paths; maps printed with sorted keys.

## 4. The meaning tables (value flow)

One file per language, `templates/<lang>/meaning.*`. **Shape**: the row's template has named *slots* where `source()`/`sink()`/plain values are placed; the table says which slot flows to which, under which condition.

```
row: TernaryLikeIf--basic            # Go IfStmt, plain
template: |
    var x = {A}
    if d() { x = {B} }      # slot B in the then-branch
    {SINK}(x)
flows:
  - id: if-then      from: B   to: SINK   via: assign      implicit: false
  - id: if-else      from: A   to: SINK   via: fallthrough implicit: false
  - id: if-cond      from: COND to: SINK  via: control     implicit: true
```

Each `flow` entry names the two slots and the reason (`assign`, `call-arg`, `return`, `field`, `elem`, `control`, `deref`, …). The generator makes, **per flow**, a *positive* fixture variant (the source goes in `from`, a constant in all other slots, the sink at `to`) and a *control* variant (the source goes into a slot that the table says does **not** reach `to`; one control per row is enough, chosen as "the other value slot"). The table is the only hand-written part of the value-flow truth: ~3–6 lines per row, ~330 rows → ~1,500 lines in all.

Table rules: (1) write only what the *language* says (an assignment copies, `x op= y` flows both, `defer` argument evaluated at the `defer` statement, a closure captures by reference); (2) never write a flow because a tool finds it; (3) implicit flows are written, with `implicit: true`; (4) a slot with no flow gets no line (the controls come from the generator).

**Checking the tables by running (not part of the truth).** For explicit flows, the source returns a distinctive value and the sink records its argument; the harness checks that a `flow:true` row *observed* the value at the sink in at least one decision sequence, and that a `flow:false` control never did. For implicit flows (control dependence) the same fixture is run with two source values and the sink's observed behaviour is compared (noninterference test): different → flow; the same in all decision sequences → no flow. A disagreement between the table and the run fails the test in CI (the table is wrong, or the template is). The truth file still comes from the table; the run is the guard that it matches the language. This is cheap (the runs are already done for CFG) and it is the thing that stops the table from being "written by hand and believed".

Limits: the run proves a flow exists on some path; it cannot prove "no flow" for all inputs. Controls are therefore chosen so that the absence is by construction (the slot is overwritten or never read), and the check is only a sanity test.

## 5. Repository layout

The task's proposed layout is kept, with these additions:

```
grammar/<lang>/        lister (Go program for go and rust; Dart program for dart) and kinds.txt
templates/<lang>/      table.*  (kind → rows → template file + implicit_calls + fresh_process)
                       meaning.*  (value-flow meaning tables)
                       *.tmpl    (templates)
fixtures/<lang>/       generated (committed): <fixture-id>.<ext>, plus driver.<ext> generated per language
truth/<lang>/          taken by running (committed)
harness/               generator, runner (DFS driver sources are generated from harness/rt),
                       coverage-table writer, `check` command (the CI entry)
COVERAGE.md            generated
docs/DESIGN.md         this
```

**Tool language.** The generator and harness are written in **Go (stdlib only)** for all three target languages. Reason: Go is already needed, `text/template` and `encoding/json` are in the stdlib, one language to maintain; the per-language runtime files (`rt`) are templates the Go tool writes out. The only non-Go sources written by hand are the Dart lister (needs `analyzer`) and the small `rt` runtime templates. Alternative: each language generates its own fixtures (Dart in Dart, …): more code in three toolchains, no gain. The generator must not depend on iteration order of any `map` (sort keys) or on the time/locale/host.

`COVERAGE.md` per row: kind, variant, state (`template` / `todo` / `n/a: <reason>`), fixture path, the count of `d()`/marks/implicit calls. `todo` is allowed in stage 2–3 and must be 0 for the first goal (CI check `check --no-todo`, switched on at the end of the first goal). `n/a` without a reason fails the check, and so does a reason that is only "hard" / "complex" / "difficult" (a small denylist of words in the checker; the reviewer does the rest).

## 6. CI

Workflow `ci.yml` gains jobs (the existing workflow stays; I would add the job in stage 2, not now):

```
jobs:
  go:    runs-on ubuntu-latest   # actions/setup-go (go-version-file or pinned)
  dart:  runs-on ubuntu-latest   # dart-lang/setup-dart (pinned)
  rust:  runs-on ubuntu-latest   # rustup toolchain pinned in rust-toolchain.toml (with rust-docs)
```

Each job (the three run in parallel) does:

1. `harness check-grammar`: run the lister, diff `kinds.txt`, check that the table covers it (goal 5), and that no `todo` remains (end of first goal).
2. `harness generate`: regenerate `fixtures/<lang>` and `COVERAGE.md` and `git diff --exit-code` (goal 4).
3. Build and run the fixtures: `harness take-truth`, then `git diff --exit-code truth/` (goals 3 and 4). Run it **twice** and compare (determinism, catches ordering bugs without waiting for a diff).
4. The table-vs-run checks of §4.

Pinned toolchain versions live in the repo (`go.mod`/`go-version`, `.dart-version`/`pubspec.yaml` sdk, `rust-toolchain.toml`); renovate (already present) can propose bumps, and **a bump PR is the event that makes goal 5 fail**: the lister output changes, the table lacks a row, the check fails. To also notice *before* a bump, a scheduled workflow (weekly) runs the lister against the **latest stable** toolchain and fails when the list differs; this is outside the 10 minutes budget (separate workflow, `schedule`).

**Time estimate** (ubuntu-latest, 4 vCPU). These are estimates, not measurements; Stage 3 should measure them and Stage 2 checks the Go part first.

| Step | Go | Dart | Rust |
|---|---|---|---|
| toolchain setup (cached) | 0.3 min | 0.3 min | 0.5 min (rust-docs included) |
| lister + coverage check | <0.1 | 0.5 (`pub get`, analyzer parse) | <0.1 |
| generate + diff | <0.1 | <0.1 | <0.1 |
| compile fixtures | 0.3 (one package per fixture, parallel) | 0.3 (one kernel compile of the driver, JIT) | 3–4 (one crate with ~100 modules, debug, no deps; incremental off) |
| run all sequences in-process | <0.2 (+ ~20 `fresh_process` × 0.05 s) | 0.5 (+ ~20 × 0.4 s) | 0.2 (+ ~20 × 0.05) |
| second run for determinism | ×2 of the two rows above | | |
| **total** | **~2 min** | **~3 min** | **~6–7 min** |

Longest job decides: **≈ 7 min** with a margin of 3 min. Rust is the long pole; mitigations if it grows: split fixtures into 2–3 crates (matrix), `-C debuginfo=1` (line tables only; enough for backtraces), `codegen-units` high, `-C link-arg=-fuse-ld=lld`. The determinism rerun can be limited to run-only (compile once).

## 7. Later work, kept in mind

- **Comparing with tools.** Truth is JSON Lines keyed by `fixture` and position; an adapter turns a tool's output (rivus first) into the same shape, and `harness compare` prints misses/extras per row. Positions use `file:line:col` relative to the fixture so adapters need no path mapping. Nothing in this design depends on a tool.
- **Performance benchmarks.** The generator is a function `kind-template + parameters → source`; the same text/template machinery can take a size parameter (`N` mutually recursive functions, depth `N` of nested structs, `N` interface implementations, `N` closures passed to one helper). The generator's output type should therefore be "a set of named sources" rather than "one file", and templates may use `{{range}}`. These fixtures would live under `perf/` and would not be committed generated (or committed at one small size).

## 8. Where the first goal is unrealistic or should be revisited

1. **"Every row `template` or `n/a`, no `todo`" over ~500 rows.** It is achievable only if rows are cheap. Rows like Dart `ExtensionTypeDeclaration`, Rust `async` blocks (need an executor: stdlib has none; fixtures would hand-write a minimal `block_on` with `std::task::Waker`/`Wake`, ~25 lines, and it is deterministic if the future never really parks) and Go `select` are costly. I suggest: reach "no unexplained `todo`" per language in sequence (Go, Dart, Rust) and treat "no `todo` at all" as the end-of-stage goal, not a per-PR one.
2. **Reason-less `n/a` is checkable only superficially.** The checker can require a reason string; whether the reason is true (the kind really is not involved in flow or control) is a review question. Kinds such as Go `ChanType`/`StructType` and Dart `TypeAnnotation` are fine; kinds such as `Dart ParenthesizedExpression` or `Go ParenExpr` are not "involved in neither" in a strict sense (they only group), and I would mark them `template` with a one-line fixture showing that grouping changes nothing.
3. **Rust kind list is from the Reference, not from rustc** (§1.3). It lags and has no count for std macros. "Mechanically, no human picks" is therefore weaker for Rust.
4. **Dart kind list follows the `analyzer` version, not the SDK** (§1.2), so goal 5 ("a toolchain upgrade adds a kind, CI fails") holds for Dart only if the `analyzer` bump travels with the SDK bump (renovate groups, or one command in the harness that checks that the analyzer's `sdk` constraint admits the pinned SDK).
5. **Go call-site columns are missing** and the approach relies on one call per line. Truth for Go is `line` precision with `col: 0`. A tool that reports columns must compare on line for Go. This is a language limit, not something the benchmark can fix.
6. **Backtrace-based call observation in Rust is fragile.** The `Backtrace` text format is not a stable API; inlining, `#[inline(always)]`, and closures called inside std can move the attributed frame. Mitigation: debug build, a row-level assertion of every `implicit_calls` entry (§2.3), and a unit test of the frame parser against a few known fixtures. If this proves unworkable, the alternative is to write the *explicit* calls' positions with `#[track_caller]` + `Location::caller()` and to record the implicit ones by the callee's probe only (callee known, site unknown → `site: null`). I would ask the user then.
7. **Concurrency rows** (Go `go`/`select`/channels, Dart isolates/`Future`/`Stream`, Rust threads/`async`) have nondeterministic parts. The design forces one order where the language allows it and marks the rest `n/a` with the reason that the order is not decided by the language; that is a judgement the user should look at once per language.
8. **"Truth is never tailored to a tool" vs the 6-`d()` bound and K=2 loops**: the bound is a property of the benchmark, not of the language; loops with more than two iterations are not in the truth. This is by design but should be stated next to the truth (`_meta.json` does).
9. **Tooling versions are a moving target.** The versions here (go1.27.4, Dart 3.14.1, rustc 1.100.0) are the sandbox's; CI will pin its own; truth is therefore generated once on the CI platform (linux/amd64) and the committed truth must come from there. Developers on macOS will see platform diffs only if a fixture is platform-dependent (none should be); this is part of what the second determinism run checks.
10. **10 minutes**: fine on paper (~7 min, Rust the long pole) but unmeasured. I would measure the Go part in stage 2 before committing to the design for the other two.

## 9. Decisions needed from the user

1. **Dart `analyzer` dependency (§1.2)** for `grammar/dart/` only. Recommended: add (dev-time, pinned by `pubspec.lock`). Alternative: no list for Dart (not acceptable with the first goal), or a hand-kept list (against the principle).
2. **Rust kind source (§1.3).** Recommended: the Rust Reference grammar from the `rust-docs` component (no dependency). Alternatives: `syn` (dependency; lags the same way), or a nightly-only lister from rustc's AST (second toolchain in CI). Also: may std macros (`println!`, `vec!`, `assert!`, `?`-like helpers) be added to the Rust table by hand as a short fixed section?
3. **Tool language (§5).** Recommended: Go stdlib for generator and harness for all three languages. Alternative: each language's own tooling.
4. **In-process exploration with `fresh_process` exceptions (§2.1)** instead of one process per decision sequence. Recommended.
5. **`assert` in Dart (§2.4):** asserts on as primary truth, both recorded when they differ. Recommended.
6. **Order of work for the next stages:** Go end to end first (cheapest, no dependency, stdlib has everything), then Dart, then Rust. Recommended; each language ends at "no `todo`" before the next starts.
