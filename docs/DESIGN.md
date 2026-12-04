# rivus-bench: stage 1 design

This is the design for the first goal of rivus-bench: a coverage table of syntax kinds for Go, Dart and Rust, a fixture for each kind, and ground truth taken by running the fixtures. It contains no code. Stage 2 and later start after this is reviewed.

The user's answers to the open decisions (review of this design) are recorded in [§9](#9-decisions) and the stage plan, changed from the first instruction, is in [§10](#10-stages).

## 0. Versions checked

All claims below were checked (or are marked "not checked") against:

| Tool | Version |
|---|---|
| Go | go1.27.4 darwin/arm64 |
| Dart | 3.14.1 (stable) |
| Rust | rustc / cargo 1.100.0 (stable). `rust-docs` component installed. |

Experiments (throwaway, not committed): enumerating `go/ast` with `go/types`; listing the Rust Reference grammar in the `rust-docs` component; trying `dart pub get` for `analyzer`.
The last one failed in the agent sandbox (`Got TLS error trying to find package analyzer at https://pub.dev`), so **the Dart numbers below are estimates that were not checked**. CI on GitHub Actions can reach pub.dev.

### 0.1 Language versions are pinned and recorded

The semantics of several rows depend on the *language version*, not only on the toolchain, so the version is pinned in the repository and recorded in `_meta.json` (§3):

| Language | Where it is pinned | What depends on it |
|---|---|---|
| Go | the `go` line of the fixtures' `go.mod` | loop variables are per iteration from 1.22; range-over-func needs 1.23 |
| Dart | the SDK lower bound in `pubspec.yaml` (this *is* the language version) | patterns, records, extension types, and later features exist only from their version |
| Rust | the `edition` (2024) in `Cargo.toml` | in 2024 the drop time of temporaries in `if let` scrutinees and of the temporaries in a block's tail expression changed |

Rule: the language version is the one of the pinned toolchain (go 1.27 on go1.27.4, Dart `^3.14`, edition 2024), so that every kind the lister prints from that toolchain can be written in a fixture. A toolchain bump changes the language version in the same pull request; the truth diff shows what changed.

## 1. Syntax kinds

Principle: every language gets one small *lister* that prints the kinds the toolchain knows, one per line, sorted, into `grammar/<lang>/kinds.txt` (committed). The *table* (`templates/<lang>/rows/<Kind>.json`, one file per kind, see §5) has a row for each kind or for each split of a kind. A test fails if a listed kind has no row, or a row names a kind that is no longer listed.

Every row has one of four **states**: `template` (a fixture whose whole truth is deterministic), `nondeterministic` (a fixture and the truth that is deterministic: the language does not decide the order of some of its events, §2.1; it needs a template and a reason that says what is not decided, and has no `order`), `todo` (not written yet) and `n/a` (not executable, with a reason). Only `n/a` and `todo` have no fixture.

A kind with several meanings is split in the table: `kind` → `kind#variant`. A kind that is not split has one row with variant `-`; its `split` column is `-` in `COVERAGE.md`. The lister output is the source of truth for kind names. Every row has a `split` column with one of two values:

- `machine`: the variants come from an enumeration the toolchain provides, and the *generator* makes the rows: Go `go/token` (the operator of `BinaryExpr`, `UnaryExpr`, `AssignStmt`, `IncDecStmt`; the keyword of `BranchStmt` and `GenDecl`), Dart analyzer's `TokenType` (the operators of `BinaryExpression`, `PrefixExpression`, `PostfixExpression`, `AssignmentExpression`). A short, reviewable "operator class" table (for example Go `&&`/`||` short-circuit versus the rest) is used **only to share a template** between operators that behave alike; the **rows stay one per operator** (grouping rows would blunt what the machine enumeration is for).
- `hand`: the split follows the meaning, which no enumeration gives (Go `range` by the ranged type, Dart's 3 forms of `for`, `CallExpr` function/method/closure/…). The table records the split and the reason, written once.

`COVERAGE.md` shows the column, so a reader sees which rows a human chose.

**Traps (`source: trap`).** Some pitfalls are not a syntax kind: Rust std macros (`println!`, `vec!`, `assert!`, `format!`, …), Go `fmt` calling `String()`, `sort` calling `Less`, `errors` calling `Is`/`Unwrap`, Dart `List.sort` calling a comparator, Dart's cascade, `late`, `await for` and so on. They are rows of the same table, in the same `templates/<lang>/rows/<Kind>.json` files and with the same fields, with `source: trap`. The row's `kind` is the trap's name (lowercase words joined by `-`, such as `null-aware-cascade`), its variant is `-`, and the file is named after it. The only fields that grammar rows lack are `fixtures`, `fixture_implicit` and `grep`. A trap row shows its trap in one of two ways:

- **its own template** (`template` set, `fixtures` empty): the fixture is `fixtures/<lang>/<kind>` like any row's, written by hand with its `implicit_calls`. Go's `fmt-string` (`fmt.Sprint` and `Sprintf` calling `String()`, implicit kind `tostring`, `via_entry` `fmt.Sprint` / `fmt.Sprintf`) is of this kind, and so are `fmt-error`, `fmt-format` and `fmt-gostring` (`fmt` calling `Error()`, `Format()`, `GoString()`; `tostring`) and `errors-is`, `errors-as`, `errors-unwrap` (`errors.Is` / `As` / `Unwrap` calling the `Is` / `As` / `Unwrap` methods of the chain; implicit kind `std-callback`, the call of the `errors` function is the site and `via_entry`); `sort-sort`, `sort-slice`, `sort-search`, `slices-sortfunc`, `slices-indexfunc` and `strings-map` are the std callbacks (`sort` calling `Len` / `Less` / `Swap` or a comparator, `slices` and `strings` calling the function they are given; `std-callback`);
- **the fixtures of other rows** (`fixtures` set, `template` empty, `state: template`): the trap is a syntax some grammar rows' fixtures already contain (Dart's `?..` is in the fixture of `CascadeExpression`), so nothing is generated for it. `fixtures` lists the fixture ids (directory names under `fixtures/<lang>`), and `grep` is a regexp that the code of every one of them has to match (comments are cut off first; the committed fixtures have no wrapper). `go test ./harness/traps` fails when a fixture does not exist or does not match.

The row's `implicit_calls` are the implicit-call kinds the trap makes (Dart: interpolation → `tostring`, `late` → `lazy-init`, a `call` method → `call`, `await for` over an `async*` generator → `await-for`); a trap with none lists none. `go test ./harness/traps` also fails when one of them is not an `implicit: true` line of that kind in the committed `truth/<lang>/<fixture>.calls.jsonl` of every fixture the row names that expects it (a row with its own template: its own fixture), a fixture that has the trap's syntax but not the call stays listed: the optional `fixture_implicit` (fixture id → kinds, possibly `[]`) gives that fixture its own expected kinds in place of the row's `implicit_calls` (the grep is kept: it shows that the fixture has the syntax, which the truth alone does not). Both checks run for every language that has trap rows. In `COVERAGE.md` the `implicit` column of a pointer row shows the expected kinds (`-` when none) instead of a count, and the grammar rows the row covers are the fixtures in its `fixture` column. Dart's 32 traps are of this kind; `docs/DART-TRAPS.md` is gone, `COVERAGE.md` lists the rows.

Trap rows are **not counted in the grammar coverage** (goal 5 and the "every listed kind has a row" check look only at `source: grammar` rows). `COVERAGE.md` has them in the same table, after the grammar rows (the `source` column says which they are), with their count in the line above it; `coverage.json` counts them apart for the badges.

### 1.1 Go: `go/ast` (stdlib only)

**How.** A Go program imports `go/ast` through `go/importer` (`"source"` compiler) and `go/types`, and lists every exported struct type in the package that has a `Pos()` method (that is, implements `ast.Node`). Checked: this gives **58 types** on go1.27.4. Not syntax a user writes, and recorded as `n/a` with reason by the table: `Comment`, `CommentGroup`, `Directive`, `File`, `Package`, `Object`, `BadDecl`, `BadExpr`, `BadStmt` (the parser's error nodes), and `FieldList`/`Field` (parts of other kinds, covered by the kinds that contain them: struct types, signatures).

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

**Splits**: `ForStatement`/`ForElement` by `ForParts` (`for(;;)`, `for-in`, `for` with patterns), `await for`; `SwitchStatement` / `SwitchExpression` / `SwitchPatternCase` / old-style `case` with `continue label`; `IfStatement` / `IfElement` with `case`; `MethodInvocation` (function, method, `?.`, cascade section, `call()` object, implicit `.call`); `PropertyAccess` (getter, `?.`, setter side); `AssignmentExpression` (`=`, `??=`, compound, to property/index/setter); `FunctionExpressionInvocation`; `ConstructorDeclaration` (generative, factory, redirecting factory, const, initializer-list forms, super parameters); `MethodDeclaration` (method, getter, setter, operator); `MixinDeclaration`, `ExtensionDeclaration`, `ExtensionTypeDeclaration`; patterns (one row each: list, map, record, object, relational, cast, null-check, null-assert, logical-or/and, constant, variable, wildcard); `FunctionBody` (sync, `async`, `async*`, `sync*`); `YieldStatement` (`yield`, `yield-star`: `yield*` runs another generator or stream inside this one); `AwaitExpression` (one row, `-`: the await suspends until the future completes, a failed future throws at the await).

**Estimate** (not checked here): the visitor has roughly 170–190 methods. About 60 are declarations, types, directives, comments, annotations and literal parts that are `n/a`; about 110 become one or more rows → **~220–260 rows**.

### 1.3 Rust: the Rust Reference grammar shipped with the toolchain

The task suggests rustc AST kinds or `syn`. Neither is a good fit on stable:

| Option | Mechanical? | Stable? | Dependency | Notes |
|---|---|---|---|---|
| **A. The Rust Reference grammar in the `rust-docs` rustup component** | yes | yes | none | Checked: `share/doc/rust/html/reference/*.html` of 1.100.0 has 286 distinct `id="grammar-…"` productions; 237 in the chapters of interest (expressions 70, patterns 29, items ~50, attributes 12, macros 17, types ~20, paths 17, bounds 9, statements 3). Versioned with the toolchain (`crates1.100.0.js` sits beside it). It is documentation, not the compiler: the grammar may lag behind rustc by a release. |
| B. rustc's `ast::ExprKind` etc. via `rustc_private` / `-Zunpretty` | yes | **no** (nightly) | none | Nightly-only. A nightly lister is possible (nightly 2026-11-15 is installed here) but the project's rule is that the *fixtures* stay stable, and CI would need a second toolchain. Possible as a cross-check only. |
| C. `syn`'s enums (`Expr`, `Pat`, `Item`, `Stmt`, `Type`) | yes, by parsing syn's source with syn | yes | **syn** (+ `proc-macro2`, `quote`, `unicode-ident`) | A third-party grammar of its own; lags new syntax too; the list is not "from the toolchain". Adds a build/run dependency to a repository that has none. |

**Proposal: A, with no dependency.** The lister (a Go program, stdlib `regexp`/`os`) walks the Reference chapters and prints each production id as `Chapter.Production`. `rust-docs` is a rustup component that is *not* assumed to be on the runner (not checked; the runner's profile may be minimal), so `rust-toolchain.toml` lists it in `components` (§6); CI pins the toolchain by version. If the user prefers the compiler's own list, B can be added later as a cross-check without changing anything else. (A and C could also both be used and compared; I do not recommend that for stage 2.)

Weakness to know: Reference productions are not one-to-one with rustc kinds (for example `IfExpression` covers `if`, `if let` and let-chains; `ArithmeticOrLogicalExpression` is one production for 10 operators). That is what the *split* is for. Macros: `macro_rules!` definition and invocation (statement / expression / item position) are grammar rows; the std macros (`println!`, `vec!`, `assert!`, `panic!`, `matches!`, `format!`), which are not syntax but whose expansions have control flow and implicit calls (`Display::fmt`), are `source: trap` rows (user's decision, §9).

**Splits**: loops (`loop` with value / `while` / `while let` / `for` / labeled); `if` (plain / `if let` / let-chain / `let else` is a statement); `match` (guard, `@` binding, or-pattern, range pattern); `OperatorExpression` by operator (arithmetic traits, comparison traits, lazy boolean, `?` on `Result` / `Option`, deref `*` with `Deref`, borrow, cast `as`); closures by capture (`Fn`/`FnMut`/`FnOnce`, `move`); calls (function, method, trait method, trait object `dyn`, generic, closure call, associated function, UFCS path); `async` block, `.await`; `unsafe`/`const` blocks; items (`fn`, `struct`, `enum`, `impl`, `trait`, `impl Drop`, `const`, `static`, `mod`, `use`, `type`, `union`, `extern`); `impl Trait` in argument / return position.

**Estimate**: ~237 productions, of which ~110 are in the lexical/types/paths/visibility/attribute/generics/`use` area and `n/a`; ~125 syntax-bearing productions → **~160–200 rows**.

### 1.4 Total

~500 grammar rows, plus trap rows (about 30–40 over the three languages, a guess). Template count at the end of the first goal: **~330** (grammar) + traps. This is a lot of per-kind work and is the main risk of the first goal (§8).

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

**Isolation.** Between runs the driver clears the marks and the call log. To catch state that leaks between runs, the driver runs the all-`false` sequence **first and again last** and the two results must be equal; if not, the fixture must be marked `fresh_process` (or the template fixed). Fixtures that depend on process-level state (Go `init` order, package-level initialization, Dart `late` top-level / static initializers, Rust `static` lazy state) set `fresh_process: true` in the table and the driver is started per sequence for them (given as `--seq 1,0,1` instead of the in-process walk). The number of such fixtures is small; the cost is bounded.

**Non-determinism.** Fixtures never contain map iteration (Go, Rust `HashMap`), `select` with several ready cases, goroutines / isolates / threads that run concurrently without synchronization, or `Future` completion races. Where a kind requires concurrency (Go `go`, `select`, channel send/recv; Dart `Isolate`, `Future`, `Stream`; Rust `thread::spawn`, `async` executors) the template either (a) forces one ordering with synchronization the template owns (unbuffered channel hand-off, `await` of the only pending future, `join` immediately after spawn) and `t()` is only called in the part whose order is forced, or (b) is marked `n/a` with the reason "order not decided by the language" for the part that is not (for example: which of two ready `select` cases is taken is *random by specification*, so the row is "template" only for the one-ready-case form and the `default` form). Truth for concurrency rows records `order: forced` in its metadata so that a later tool comparison can tell that apart (the row's `order` field, copied to every cfg and calls line of the fixture).

### 2.2 How `d()` gets the sequence

Per language, a global (`var`/top-level/`static`) holds the current prefix and a cursor. `d()` returns `prefix[cursor++]` if `cursor < len`, otherwise `false`, and counts the call. No environment variable, file or process argument is needed for the in-process walk. For `fresh_process` fixtures, the sequence is passed as the first argument (`--seq 1,0,1`).

- **Go**: package `rt`, `var seq []bool; var cur int`. Marks `rt.T(n)`. Panics from the fixture are recovered by the driver and recorded as the end of the run (`end: "panic"`), so a sequence that panics is still a sequence.
- **Dart**: library `rt.dart`, top-level state. Uncaught exceptions are caught in the driver with `runZonedGuarded` and recorded as `end: "throw"`. `async` fixtures: the driver `await`s the fixture's returned `Future`.
- **Rust**: `rt.rs` with `thread_local!` state (`Cell`/`RefCell`); the driver wraps each run in `std::panic::catch_unwind` (panic hook silenced, and the hook installed *by the driver*, not by fixtures). Release/debug: the fixtures are compiled in **debug** (`panic = "unwind"`, no inlining, debug info on) so that the probes see real frames.

### 2.3 Observing calls, implicit ones included

The requirement is: call site position → called function, **including implicit calls**, taken by running.

**Mechanism (all three languages): a probe `p("callee-id")` as the first statement of every function defined in the fixture.** (Go: function declarations, function literals, and the body of every range-over-func loop, which the generator finds by type-checking the fixture, with the standard library resolved from GOROOT so that `for v := range slices.Values(s)` counts too (any other import stays unresolved); a range expression whose type is unknown is a generator error, and `gen.Unprobed` plus a test over the committed fixtures fail on any function left without a probe.) The generator writes the probe; the callee-id is generated from the declaration (`<file>:<line>:<col> Name`). On entry the probe captures the caller's frame (the position of the instruction that called us) and appends `(site, callee)` to the call log. No change is made to the code under test other than the probe, so implicit calls (which the runtime makes, not the source) are seen exactly where the runtime makes them.

- **Go**: `runtime.Caller(2)` inside `rt.P` gives the caller file and **line** (Go does not report columns). The generator puts at most one call (or implicit-call construct) per source line in the fixtures, so the line identifies the site, and the harness **restores the real column** from the `go/ast` position of that one construct (the template row says which node it is). The truth therefore holds a real column, like the other languages. `defer`red calls and method values called by the runtime report the line of the function exit/closing brace (Go sets that for deferred calls on return), and the call of a range-over-func iterator reports the loop line (kind `range-func`; the loop body, a synthesized function the iterator calls through `yield`, is an ordinary callee at the `yield(...)` call). These are recorded as the runtime reports them and tagged `implicit`. **Deferred calls also record `stmt`**, the position of the `defer` statement that registered them: `take-truth` adds `; defer rt.S(<line>)` after every `defer` statement to the temporary copy (`harness/wrap`; the committed fixture has none, so its defers are the template's; the marker runs just before the deferred call, deferred calls being last in first out), and the next probe called by the same frame takes that line. This is how a deferred call is told from an explicit call of the same function at the same line (open-coded defers run in the function's own frame, so the stack alone cannot): the classification comes from the observed run, not from the line's syntax. The harness restores the column of `stmt` from the one `defer` statement on that line. A deferred callee must be a function defined in the fixture (a function literal is probed too). **A `go` statement** is an implicit call too (kind `go`): the first frame of a goroutine has no caller, so `take-truth` writes `rt.G(<line>); ` in front of every `go` statement of the copy (the committed fixture has none) and the goroutine's first probe takes that line as its `site` (no `stmt`: the cause is the site itself; the harness restores the column of the `go` keyword, and the call written after it is not an explicit call). The template keeps the order forced (§2.1): the spawner blocks right after the statement, the goroutine's last statement is the release, and the run waits for the exit hooks of the goroutines it started before it reads the activations. Fixtures are built with `-gcflags=all=-l` (inlining off, including the standard library), so no frame disappears.
- **Dart**: `StackTrace.current` parsed with a regular expression: Dart stack frames contain `file:line:col`, both for explicit and implicit calls (getter, setter, `toString()` in interpolation, `call()`, operators, `async` resumption points), with one exception: the frame of a `late` accessor that calls its initializer has no position (checked on the Dart 3 VM, source and kernel alike). The probe in an `async` function reports the resumption frame; the truth contains the entry call only. **`site` and `stmt` per implicit-call kind** (each follows from the stack of the run and the source, never from a tool):
  - `lazy-init` (the initializer of a `late` variable, and also of any top-level variable or static field, which the VM initializes lazily at the first read through the same accessor frames): `site` is the **read** that triggered the initializer (the first positioned fixture frame below the accessor frames); `stmt` is the **declaration**: the run gives the line of the initializer expression, and the harness restores the column of the declaration on that line, its `late` keyword if it has one, else its first token (the declaration must be on that one line, else the harness fails). The initializer runs once, so the one call has the first read as `site`. A **local** `late` variable has no accessor frame of its own, so its read has no position at all (the nearest positioned frame would be wrong, for example the caller of a closure that reads it): the harness fails on it, and a table row for it is `n/a` with that reason. Top-level and field `late` are observable.
  - `getter`, `setter`, `call` (calling an object with `call()`), `operator`: `site` is the expression that the stack reports (the name of the getter or setter, the `(` of `call` through its object, the operator token); there is no `stmt`, the cause is the site itself.
  - `pattern-getter` (a field of an object pattern, `A(x: var v)`, `A(:var v)`): the getter's `site` is the `:` of the field, not its name (checked); no `stmt`.
  - `tostring`: `site` is the string literal that is interpolated (the caller is the SDK, so `via: "std"`; no API is called in the source, so no `via_entry` and `via_syntax: "interpolation"`); no `stmt`.
  - `std-callback`: a fixture function that the SDK calls: a closure, a constructor tear-off, a comparator (`List.forEach`, `List.sort`, `toList` on a mapped iterable), or the body of a `sync*` generator consumed by an SDK function (`o.toList()`, `via_entry: "Iterable.toList"`). `site` is the call of the SDK function in the fixture, `via: "std"`, `via_entry` is that SDK function (`List.forEach`); no `stmt`.
  - `sync-star-iterate`: the body of a `sync*` generator, which runs when a `for-in` asks the iterator for its first element. `site` is the iterable of the loop, `via: "std"`, no `via_entry` (the source calls no API) and `via_syntax: "sync-star-iteration"`; no `stmt`.
  - `await-for`: the body of an `async*` generator, which runs when an `await for` listens to its stream. `site` is the `await` of the loop; no `via`, no `stmt`.
  - `yield-star`: the body of an `async*` generator that a `yield*` of another `async*` generator runs. `site` is the `yield*`; no `via`, no `stmt`. It is only the `async*` case: in a `sync*` generator the inner body runs from the SDK's iterator, so it is recorded like the outer one (`std-callback` at the consumer, or `sync-star-iterate` under a `for-in`), with no `yield-star` edge.
  - `await-std`: the body of an `async*` generator that an SDK stream consumer (`await s.toList()`) starts. The stack of the run ends at the `await` where the function is suspended, so that is the `site`; `via: "std"`, `via_entry` is the consumer (`Stream.toList`, from the source); no `stmt`.
  - Calling a generator (`sync*` / `async*`) is **not itself a call edge**: the call only creates the iterable or stream, and the body runs later at the consumer. The edge recorded is the consumer's one above (`sync-star-iterate`, `await-for`, `yield-star`, `await-std`, or `std-callback` for an SDK consumer of a `sync*` generator), never an edge at the call that created it.
  - `super-ctor` (the implicit `super()` of a generative constructor, also with super parameters): the callee is the superclass constructor; no `via`. `site` and `stmt` are the **subclass constructor's name in its declaration** (the part after the dot of a named one), or the **class name** when the class has no written constructor; `stmt` is the same position as `site`, because the cause of the call is that constructor. The frame of such a constructor has no position in the stack (only its name, `new Sub`), so the driver reports the constructor (`ctor`, e.g. `Sub`, `Sub.named`) and the harness restores the position from the source (the class declaration, then the first constructor declaration in its body). An explicit `super(...)` in an initializer list has a position in the stack and stays an explicit call at it.
  - `redirect-ctor` (the target of a redirecting factory): `site` is the creation expression that started it, at the constructor's name (the part after the dot of a named one); no `via`, no `stmt`. It is not changed like `super-ctor`: a redirecting factory has no body and no frame, so no function stands as its caller and the caller of the target is the function that wrote the creation expression; `this(...)` and `this.named(...)` in a generative constructor are explicit calls at their own position (fixture `redirectingconstructorinvocation`), and so are `super(...)` and `super.named(...)`, which call the superclass only (`superconstructorinvocation`).
  - `finally`: not an implicit-call kind. The compiler copies the `finally` block to each exit, and a call in it shows as an ordinary call at its own position (checked), so the truth records an explicit call there and the control flow is in the cfg truth.
  - Async resumption: not an edge (the entry call only, above).
- **Rust**: `std::backtrace::Backtrace::force_capture()` (stable) with debug info. Frames give symbol and `file:line:col` in debug builds. Frames for `drop_in_place`, `core::ops::deref::Deref::deref` etc. show the implicit call; the harness takes the nearest frame that belongs to the fixture crate, walking up from the probe, as the call site (so `Drop::drop` called from compiler glue is attributed to the fixture line that ends the scope; closures called by `Iterator::map` inside std are tagged `via: "std"` and take the nearest fixture frame walking up from the probe as the `site`). `#[track_caller]` is *not* used: it does not apply to the implicit calls.

**Package initialization (Go).** The initialization of the fixture's package runs before the driver's `main`, so `rt.P` records it before the first run. The runtime keeps what it recorded (marks, calls, activations) as the *prelude* and starts every run with it; `rt.D()` in the initialization is an error, since it runs once and cannot be explored. These rows are `fresh_process` (§2.1). Three implicit kinds come from it, all `implicit: true` and all marked `init` by the runtime (the immediate caller is `main.init`, the compiler's initializer of the package variables, or the runtime itself): `var-init`, a call in the initializer of a package-level `var` outside any function literal (the dependency order of the variables, not the source order, says when it runs): `site` is that call, `stmt` is the value spec it initializes; and `init-func`, a `func init()` that the runtime runs, which has no call in the source: `site` is the declaration of the `init` function (its callee id gives the position), no `stmt`. A template can add a package to the fixture directory: the lines after a `//file: dep/dep.go` line of the template are that file (`{{.Pkg}}` is the import path of the directory), whose ids carry the path (`dep/dep.go:9:6 init`). Such a package makes no mark (a mark's line is taken to be a line of `fixture.go`), and `take-truth` wraps its files too. The third kind, `import-init`, is the `func init()` of such a package: `site` is the import in `fixture.go` (no `stmt`).

**Which edges are in the truth.** The call-graph truth has only edges whose **callee is a function defined in the fixture**. Calls into the standard library from the fixture (`sort.Slice`, `fmt.Println`) are not edges of their own, except as described next.

**Calls made from inside the standard library (all three languages).** The probe does not take the immediate caller when that frame is outside the fixture (`fmt` calling `String()`, `sort` calling `Less`, `errors` calling `Is`/`Unwrap`, `slices.SortFunc` calling a closure; Dart `List.sort` comparators, `Iterable.map`, `Future.then` callbacks run from `dart:core`/`dart:async`; Rust as above). It walks up the stack to the **first frame whose file is the fixture file** and uses that as the `site`, and the record gets `via: "std"`. Go uses `runtime.Callers` + `runtime.CallersFrames` for this (not `runtime.Caller(2)`), Dart parses all frames of `StackTrace.current`. The record also carries `via_entry`: the standard-library function the fixture called to get there (for example `sort.Slice`, `fmt.Println`, `List.sort`); this keeps the std entry point in the truth even though std functions are not edges. **`via_entry` is never a runtime-internal name.** Go takes it **statically from the call site**, too (`harness/truth/gostatic.go`): the function that the std call at the site names, as written, `pkg.Func` with `pkg` an import of the fixture (`fmt.Println`, not the `fmt.Fprintln` that `Println` calls), where the site is the call (`fmt.Sprint(t)`) or the range statement whose iterator is a call (`for v := range slices.Values(s)`); a site that is not of that form (a method of a std value) makes `take-truth` fail and the template must call a package function; the runtime does not report it at all, and `take-truth` fails if the name is `runtime.`, `internal/` or a `(*T)` method (since the name is taken statically as `pkg.Func`, only an import named `runtime` could produce one; the guard is kept as a backstop). Dart takes it **statically from the call site** (`harness/truth/dartstatic.go`): the static type of the receiver and the method name as the fixture writes them (`List.sort`, `List.forEach`, `Iterable.toList`, `Stream.toList`), from a list literal, a typed local, a `var` with an understood initializer, a fixture function with a declared return type, or `.map`/`.toList` on those; if the type cannot be told `take-truth` fails and the template must use a typed local. The VM frames are never read into the truth, so an SDK bump cannot change it. Where the source calls no API, Dart records no `via_entry` and a `via_syntax` instead (§3). **Name normalization** (applied to `via_entry` only, that is, to std frame names, which only Rust reads; callee ids come from declaration positions (§3, "Callee ids (Go)" and "Callee ids (Dart)"), so two fixture closures never collapse to one name): Go and Dart need none (both take the name from the source); Rust drops generic arguments and the `::{{closure}}` and hash suffixes (`core::slice::sort::...::<impl [T]>::sort_by`, `h0123abcd`), keeping the path of the item. If the immediate caller is already in the fixture, `via` and `via_entry` are absent. Positions in the truth are therefore always fixture positions, never GOROOT/SDK paths. The truth of the Go `sort` / `slices` trap rows (`sort-sort`, `sort-slice`, `slices-sortfunc`) follows the order in which Go's sort internals call `Len` / `Less` / `Swap` or the comparator, which is observed and not specified, so a toolchain bump may change those files; such a diff is not a regression.

**Activations and their ends.** The probe also opens an *activation* (one call of the function) and the function's own exit closes it, so the run records for each call how it ended, taken from the runtime and not inferred from marks. Per run the driver writes `acts`, in the order of entry: `{"callee", "entry", "end", "nested"}`, where `entry` is the number of marks made before the call started, `end` is `return`, `panic` or `goexit` (Go) / `return` or `throw` (Dart) for **that call** (not for the run), and `nested` is true when another activation of the same callee was still open when this one started (recursion). A run in which an activation did not end is an error. **The code that records ends (and, for Go, the markers `rt.S` and `rt.G`) is a wrapper added only at `take-truth` time, to a copy of the fixtures in a temporary directory; the committed fixtures never hold it**, so the syntax the tools analyze is what the template wrote (a plain `return`, a `=>` body). The copy has the same line count, and every position the run reports is mapped back to the committed fixture before it is written to the truth.

- **Go**: the committed fixture has only the entry probe (no `rt.S` or `rt.G`: `go test ./harness/gen` fails if one is committed), a plain call statement `rt.P("<id>")` as the first statement (a range-over-func loop body gets `rt.PB("<id>")`, see §2.4). `take-truth` makes it `defer rt.P("<id>")()` in a copy (`harness/wrap`, built with `go build -overlay`; the text goes on the probe's own line, so no position moves; the `rt.G(<line>); ` in front of a `go` statement moves the rest of its line, which the map restores; a range body keeps `rt.PB` because a defer in a loop body belongs to the enclosing function). `rt.P` runs at once and returns the exit hook, which the deferred call runs when the function exits: it calls `recover()`, records `panic` and raises the same panic again if there was one, else records `return`. The probe's defer is the function's first, so it runs after the function's own deferred calls, one of which may have recovered the panic (then the call returned).
- **Dart**: the committed fixture has only the entry probe `p('<id>');` as the first statement of a body; a function written with `=>` is left as the template wrote it, with its probe recorded in a comment at the end of its line, `// @p <from>-<to> <id>` (the byte range of the expression in the line). `take-truth` adds the wrapper to a copy (`harness/wrap`): `final $a = p('<id>'); try {` as the first line of a body, `} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); }` in front of the body's closing brace, and `px(p('<id>'), () => <expr>)` around an expression body. The copy has the same line count; the columns after an edit on a line move, and the harness maps every call-site column back to the committed fixture (it subtracts the characters added before it on its line), so the truth holds positions of the committed fixture. A position inside text the wrapper added is an error.

**Classifying implicit.** A call is `implicit: true` when the call-site position holds no call expression for that callee: the harness checks with the language's parser (Go: `go/ast`; Dart and Rust: the position must not be the start of a call/method-call node — the harness gets this from the row's template metadata, which says which construct produces the implicit call, rather than parsing again). For the first goal the classification comes from the **template row**: each row lists `implicit_calls: [...]` that the template is built to trigger. The check goes **both ways** and fails the run in either case: (1) a listed implicit call that is not observed; (2) an implicit call that is observed and not listed in the row (the table does not know about it, so either the table or the template is wrong). Explicit calls are not listed; an observed call is explicit when its site holds a call construct for it. This is a test of the template, not a written truth.

**Open risks** (also in §8): Go has no column from the runtime (restored from the AST, above); Rust backtrace symbolization needs debug info and its text format is not a stable API (I would parse it with the structured `Backtrace::frames()` only when that is stable; today the `Display` text is the only stable form, and the harness depends on its `at file:line:col` lines); inlined frames in Rust are visible only without optimization.

### 2.4 Control flow (CFG) truth

The set of mark sequences over all explored decision sequences, for the whole run and per function. A decision sequence that cannot happen (`d()` answers beyond the last call) is not part of the truth because the walk only extends sequences when a `d()` call was made. Executions that have the same marks **and** the same end (`return`, `panic`, `throw`) are merged into one; executions with the same marks but different ends stay apart (key: marks + end). The decision sequences of the merged runs are kept in `d`, sorted.

**Which function a mark is in.** Marks carry no function information in their number: a mark number says nothing about where it is, and nothing in the harness tells functions apart by ranges of numbers (a template may compute a number, `rt.T(10 + n)`). The function of a mark is a fact of the source, taken exactly: the runtime records, with each mark, the fixture line of the `rt.T` call (Go: `runtime.Caller`; Dart: the first fixture frame of `StackTrace.current`, written as `lines` in the driver output), and the harness maps that line to the **innermost function body that holds it**. A function body is a block whose first statement is the `rt.P("<id>")` probe (a range-over-func body: `rt.PB("<id>")`; §2.3; Dart: `p('<id>');`, found in the source text with strings and comments stripped and braces matched from the probe's line, no `analyzer`), and `<id>` is the function id of the calls truth (`name`, `"<pos> func-lit"`, `"<pos> range-body"`). A mark on the line that opens or closes a body is an error (the templates keep every `rt.T` on a line of its own), and so is a mark whose function was not called in that run (the calls log of the run is the check).

**Projected sequences.** The *whole-run* sequence is as before: all marks of the run in order, the marks of called functions included. The *projected* sequence of a function `F` in a run is the marks of `F` only, in the order they were made; a function that was called in the run but made no mark has the empty sequence, and a function that was not called in the run has none for that run.

**Several activations.** A `func` line has one sequence per *activation* (one call), never two calls joined. The marks of `F` in a run are cut at each entry of `F` (`acts.entry`, §2.3): the marks of `F` from one entry up to the next entry of `F` are one activation's sequence (activations of one function do not overlap, except in recursion, below). Each sequence carries its own `end` from the runtime (`acts.end`: `return`, `panic`, `goexit`, `throw`), not the end of the run: a callee that panics and is recovered by its caller has `panic` while the caller has `return`. Sequences are collected per function over all runs and deduplicated as a set, key: marks + end, with the decision sequences that produced each kept in `d` (a decision sequence that makes the same sequence twice is listed once). So a helper called twice in a run gives its sequence once or twice, as the two calls differ, and a loop body that is entered twice is two short sequences, not one with an edge that is not in the function's control flow.

**Recursion.** A function with a nested activation of itself (`acts.nested`: another activation of it was still open when one began) in some run cannot have its marks cut at entries, as the outer activation's marks continue after the inner one. For such a function the sequence is the marks of the whole run joined in the order they were made, with no `end`, and its `func` line has `"activations":"joined"`. This is the only place where a sequence joins activations.

**Range-over-func bodies (Go).** The body of a range-over-func loop is a function (an activation of `range-body`), but a `defer` written in it belongs to the enclosing function, so the probe is `rt.PB("<id>")`, which records only the entry. An open body activation ends as `return` at the first of: the next entry of the same body; the next mark made while the body is not on the stack (a mark of the iterator or of the enclosing function: the body cannot run while those run); the exit of a function that started it, when that function is not unwinding by a panic. It ends as `panic` when a function that started it exits by panic while the body is on the stack (the panic came from the body or from what it called; Go does not let an iterator swallow a body's panic). The one case these events cannot tell apart, the body returned and then the iterator panicked with no mark in between, fails the run (`take-truth` reports it): every iterator in the Go templates has a mark right after each `yield` call, so it does not happen in the fixtures. The end is never inferred from the mark sequence. A body entered while another activation of the same body is on the stack (recursion through a loop body) fails the run as well. A body whose iterator is not a probed function (a standard-library iterator such as `slices.Values`: no fixture frame lies between the body and the function with the loop) has no exit hook of its own that sees a panic of the body, so a body that returned and one that panicked and was recovered by the enclosing function would both be open when that function returns; the run fails if such a body is still open then. A mark after the loop (any `rt.T`) closes it as `return`, so a template that ranges over a std iterator puts a mark after the loop.

**`runtime.Goexit` (Go).** `Goexit` runs the deferred calls and stops the goroutine; `recover()` gives `nil`, so it looks like a return to the exit hook. It is recorded as its own end, **`goexit`** (not `return`: the function never reached its return; not `panic`: nothing unwinds with a value that a deferred call could recover), for every activation it unwinds and for the run. The hook tells it by its caller on the stack, `runtime.Goexit`. A deferred call that returns normally while `Goexit` unwinds still ends as `return`. The driver runs the fixture in a goroutine of its own, so the exit ends the run, not the process.

`assert` (Dart): truth is taken with `--enable-asserts` (the analyzer-style view, where `assert` is a branch to a throw); both modes are recorded when they differ: `modes: {asserts: [...], no_asserts: [...]}`. Decision (recommended): asserts on is the *primary* truth, and the row records both. Shape as implemented (`harness take-truth -lang dart`): the cfg line always has `runs` from the asserts-enabled run (the primary truth); only when the merged runs of the two modes differ it also has `"modes":{"asserts":[runs],"no_asserts":[runs]}`, each a `runs` array as in §3. A calls line seen in one mode only has `"modes":["asserts"]` or `["no_asserts"]`. `_meta.json` has `"asserts":"enabled"`. Each fixture is compiled once (`dart compile kernel`) and the kernel file is run in both modes (and once per sequence for `fresh_process` rows).

## 3. The truth format

Tool-independent **JSON Lines** (one object per line, keys sorted, `\n` line ends, no whitespace, UTF-8). One truth directory per language, one file per fixture and kind of truth:

```
truth/<lang>/<fixture-id>.cfg.jsonl
truth/<lang>/<fixture-id>.calls.jsonl
truth/<lang>/<fixture-id>.flow.jsonl
truth/<lang>/_meta.json
```

`<fixture-id>` is `<kind>--<variant>` lower-cased and normalized to `[a-z0-9-]` (e.g. `rangestmt--map`). One row has one fixture file; the value-flow variants of §4 are separate functions inside that file.

**`_meta.json`** — the toolchain and generator versions, so a diff caused by an upgrade is visible:

```json
{"asserts":null,"k_loop_bound":2,"lang":"go","lang_version":"go1.27","max_d":6,"schema":1,"toolchain":"go1.27.4"}
```

`lang_version` is the Go `go` line, the Dart SDK lower bound, or the Rust edition (§0.1). There is no `goos`/`goarch`: the truth must not depend on the platform; the committed truth is made on CI (linux/amd64) and a diff on another platform is a bug in a fixture.

**`*.cfg.jsonl`** — first one line with `"scope":"run"` (the whole run, started at the fixture's entry function `func`), then one line with `"scope":"func"` for each function called in some run, sorted by function id (§2.4), in Go and in Dart. In Dart the `run` line also carries the `asserts`/`no_asserts` `modes` (§2.4); the `func` lines are projected from the asserts run. Each has an array of run objects:

```json
{"fixture":"typeswitchstmt--basic","func":"fixture.go:12:6 f","runs":[{"d":[[false]],"end":"return","marks":[1,2,5]},{"d":[[true]],"end":"return","marks":[1,3,5]}],"scope":"run"}
{"fixture":"typeswitchstmt--basic","func":"fixture.go:12:6 f","runs":[{"d":[[false]],"end":"return","marks":[1,2]},{"d":[[true]],"end":"return","marks":[1,3]}],"scope":"func"}
```

`func` is a function id as in the calls truth. In the `run` line, `marks` is the whole-run sequence of marks (marks of called functions included), `end` the way the run ended (`return`, `panic`, `goexit`, `throw`), and runs are one per distinct execution (key: marks + end), sorted by `(marks, end)`. In a `func` line, one run is one distinct activation: `marks` is the projected sequence of one call of that function and `end` how that call ended (`return`, `panic`, `goexit` or `throw`), key: marks + end, sorted by `(marks, end)` (§2.4). A function that has a nested activation of itself (recursion) has the line field `"activations":"joined"`, and its runs are the whole-run joined sequences with no `end`. `d` is the decision sequences that produced the run (for debugging; sorted, not part of the comparison).

**`*.calls.jsonl`** — one line per distinct `(site, callee, implicit, stmt)`:

```json
{"callee":"fixture.go:20:6 g","fixture":"deferstmt--basic","implicit":true,"kind":"defer","site":"fixture.go:14:2","stmt":"fixture.go:9:2"}
{"callee":"fixture.go:30:6 T.String","fixture":"basiclit--stringer","implicit":true,"kind":"tostring","site":"fixture.go:41:2","via":"std","via_entry":"fmt.Println"}
```

**Callee ids (Go).** `<pos> <name>`, where `<name>` is the function's name (`g`, `T.String`) for a declaration. A function literal has `<pos> func-lit` (`<pos>` is the `func` keyword), and the body of a range-over-func loop has `<pos> range-body` (`<pos>` is the `for` keyword of the loop). The position makes each id unique; there are no `func1`/`range1` counters. The edge to a range-over-func body has the `yield(...)` call as its site.

**Callee ids (Dart).** `fixture.dart:<line>:<col> <name>`, where the position is the declaration's **name token**: for a named constructor the name **after the dot** (`Box.named` at `named`), for an unnamed one the class name, for an operator the `operator` keyword (not the operator token), for a getter or setter its name (after `get`/`set`), and `<name>` is the probe's name for it, set by the template (`probe`/`eprobe` in `harness/gen/dart.go`): `f` for a top-level function, `T.m` for a member, `T.named` for a named constructor, an unnamed constructor as `T` (or `T.new` where the template writes it that way), an operator as `T.+`, `T.[]`, `T.[]=`, `T.==`, a getter or setter by its name (`T.v`), and `<pos> func-lit` for a closure (`<pos>` is the start of the function expression). As in Go the position makes each id unique.

`stmt` is present on every implicit call made by `defer` (§2.3): the position of the `defer` statement, while `site` is where it ran. In Dart it is present on every `lazy-init` call (the position of the declaration, while `site` is the read) and on every `super-ctor` call (the same position as `site`) (§2.3 lists `site` and `stmt` for each Dart kind; the other kinds have none). A deferred call and an explicit call of the same function at the same site are two lines, told apart by `implicit` and `stmt`. `kind` is the template's tag for an implicit call (`defer`, `drop`, `deref`, `tostring`, `getter`, `lazy-init`, `from-conv`, `range-func`, …), absent for explicit calls. `via` is `"std"` when the immediate caller is in the standard library and `site` is the nearest fixture frame (§2.3); `via_entry` is the std function the fixture called, written as the source names it (Dart: from the call site, `Type.method`); `via_syntax` (Dart only, instead of `via_entry`) names the syntax construct that called into the SDK when the source calls no API, one of `interpolation` (string interpolation calls `toString`) and `sync-star-iteration` (a `for-in` drives a `sync*` body); all absent when the caller is the fixture. Only edges whose callee is defined in the fixture are lines (§2.3). Positions are `file:line:col` relative to the fixture file, always with a real column (Go: restored from the AST).

**`*.flow.jsonl`** — value flow, generated from the meaning table (§4): one line per `(source, sink)` pair, i.e. per variant function (`func`) in the fixture file:

```json
{"fixture":"ifstmt--basic","flow":true,"func":"flow_if_then","id":"if-then","implicit":false,"sink":"fixture.go:10:7","source":"fixture.go:8:9"}
{"fixture":"ifstmt--basic","flow":false,"func":"ctrl_if","id":"if-control","implicit":false,"sink":"fixture.go:16:7","source":"fixture.go:15:9"}
```

`flow:false` lines are the *controls*. `implicit:true` marks flows through control dependence (they stay in the truth; a tool may choose not to track them, but the comparison then reports the miss, it does not drop the line).

Properties required by goal 4: keys sorted in every object and example above; lines sorted; no timestamps; positions only from the fixture; no absolute paths; maps printed with sorted keys.

## 4. The meaning tables (value flow)

One file per syntax kind, `templates/<lang>/meaning/<Kind>.json`. **Shape**: the row's template has named *slots* where `source()`/`sink()`/plain values are placed; the table says which slot flows to which, under which condition.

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

Each `flow` entry names the two slots and the reason (`assign`, `call-arg`, `return`, `field`, `elem`, `control`, `deref`, …). The generator makes, **per flow**, a *positive* variant (the source goes in `from`, a constant in all other slots, the sink at `to`) and, per row, a *control* variant (the source goes into a slot that the table says does **not** reach `to`; one control per row is enough, chosen as "the other value slot"). A variant is **a separate function inside the row's one fixture file** (`flow_<id>`, `ctrl_<n>`), not a separate file; so the file count stays at one per row, and the §3 example (positive and control lines in one fixture) matches. Variants have at most 3 `d()` each. The table is the only hand-written part of the value-flow truth: ~3–6 lines per row, ~330 rows → ~1,500 lines in all, which generate roughly 330 × (4 positives + 1 control) ≈ **1,600 functions** (the §6 estimate is counted on this).

**The Dart files (`templates/dart/meaning/<Kind>.json`).** Each file is one JSON array with the entries of one kind (the file name is the kind); one entry per row: `{"row": "IfStatement#if", "slots": [...], "control": "U", "body": [...], "flows": [{"id", "from", "to", "via", "implicit"}]}`. `row` is `Kind#Variant`. `body` is the code of the variant functions, one string per line, with `{SLOT}` placeholders; in a variant the `from` slot becomes `source()`, the `SINK` slot becomes `sink`, and every other slot becomes its own constant `10*(i+1)` (`i` is the position of the slot in `slots`), so that a branch or a condition changes what the sink sees; `source()` is the value of the current check pass (-1 outside it). `to` is always `SINK`. Two optional fields: `"decls": [...]` are top-level declarations (classes, mixins, extensions, an `async*` generator, ...; same `{SLOT}` placeholders) written before the variant function; if they use a slot or `{V}` (which becomes the variant's function name, to make names unique) they are written once per variant, otherwise once per entry, before the first variant. `"async": true` makes the variants `Future<void> flow_x() async`, which `runFlows`/`runDriver` await (`FutureOr<void> Function()`). `control` names a slot that no flow reads; the control `ctrl_1` has the source there. `harness generate -lang dart` appends `flow_<id>` (`-` as `_`) and `ctrl_1` to the row's `fixture.dart` after a marker comment (each with a probe, at most 3 `d()`; the static `d()`/`t()` counts of COVERAGE.md stop at the marker), and `harness take-truth -lang dart` writes `truth/dart/<fixture-id>.flow.jsonl` with the positions of `source()` and `sink()` found in those functions (the control has id `ctrl-1`). The driver of a row with variants also has `--flows <values>`, which runs them: the check described below.

Table rules: (1) write only what the *language* says (an assignment copies, `x op= y` flows both, `defer` argument evaluated at the `defer` statement, a closure captures by reference); (2) never write a flow because a tool finds it; (3) implicit flows are written, with `implicit: true`; (4) a slot with no flow gets no line (the controls come from the generator).

**Checking the tables by running (not part of the truth).** `harness take-truth` runs every flow variant (each `flow_<id>` and `ctrl_1`, explicit and implicit alike) once per source value, with all of its decision sequences, and records what `sink()` receives in each run. The runtime passes the source values in (`source()` returns the one of the current pass); they are the same for every row, deterministic, and recorded in `truth/<lang>/_meta.json` as `flow_sources`. They differ in their bits so that common operators do not collapse them (`-1 & 20` and `-2 & 20` are both `20`), there are at least 3, and they lie on both sides of 0 (a condition `c >= 0` must have both outcomes). The rule asks whether the sink's value **changes** when only the source's value changes, never whether the value **arrives** (equality with the source): for each source value, the set of sink traces over all decision sequences is taken (the order of the sequences does not matter); the sink *changes* if that set differs between two source values. Two failures, both fail `take-truth` and so CI:

1. `flow: true` and the sink never changes for any source value: the flow is not observable. Fix the template's constants (not the truth) so that it is.
2. `flow: false` (the control) and the sink changes: the table (or the template) is wrong.

The truth file still comes from the table; the run is the guard that it matches the language. The check code is shared (`harness/truth/flowcheck.go`: the source values, the "changes" rule, the two failures); a language only supplies a driver that prints the sink traces (Dart: `--flows` of `harness/rt/dart/rt.dart`; Go: `-flows` of the generated `main.go`, with `rt.RunFlows`, `rt.Source` and `rt.Sink` in `harness/rt/go/flow.go`). **Go** variants are plain top-level functions `func flow_x() {` in the fixture file after the same marker (the generator adds the probe like for any function and a `flowVariants` map the driver reads; the driver offers `source()` and `sink(v)`, so a body is written as in Dart); at most 3 `rt.D()` sites each. The Go tables (`templates/go/meaning/<Kind>.json`) have the same shape as Dart's without `async`; a body line is Go code (`sink(x)`, `rt.D()`), with at most one call expression per line besides the `rt.*` ones, so a call is put in a variable first. The decisions for them are in §4.1.

### 4.1 Go: what the tables write

Same rules as above; these are the decisions for Go that the rules leave open. The tables were built in a stack of five pull requests, by kind: assignment, calls and returns; closures, fields, embedding and pointers; containers and channels; `defer`, `recover`, type assertions, `select` and `go`; the std-callback traps (`fmt`, `errors`, `sort`, `slices`, `strings`).

- **Copy or share.** A variable, an argument, a result, an array and a struct are copied (a flow in the table has `via: assign`, `call`, `return`); a pointer, a slice, a map, a channel and a closure's captured variable are shared, so a write through one name is read through the other (`via: deref`, `elem`, `field`, `capture`). The controls of a row use this: a copy that is overwritten after the copy does not reach the sink.
- **Map values** are elements: a value stored by a literal, `m[k] = v` or `m[k] op= v` reaches every read of `m[k]` (`m[k]`, comma-ok, `range` value) with `via: elem`, and `m2 := m` shares the map.
- **Map keys.** A key reaches the *variable* that `range` gives for it (`via: key`, a copy), and nothing else explicit: a key is never the result of a read. A key does decide which entry a read returns or a write changes, and that is a flow of its own, `implicit: true`, `via: index-select`, from the key operand to the result of the read (and from the key operand of a write to the reads after it). It is written only where the check can see it: the key is made from the source with `& 1` and the sink changes with the source: either the map has entries at both 0 and 1, or the key selects between a present entry and a missing key whose comma-ok `ok` branch gives a different value (`AssignStmt#comma-ok`) (a map keyed by the constants the other slots take would never change). A missing key gives the zero value, which is what the comma-ok `ok` flag shows. Map iteration order is not decided by the language, so a `range` over a map in a variant has one entry.
- **Implicit flows** (control dependence: an `if` or `switch` on the source, a comma-ok flag, a type switch) are written with `implicit: true` where the run shows them.
- **Rows without a table.** A row may have no meaning entry when no value moves in it differently from the rows that have one (for example the `select` forms whose order is not decided, `go` loops, range-over-func forms other than the plain iterator, rows whose fixture has no import the variant would need). Its cfg and calls truth are unchanged.
- **Why a row has no flow truth (`flow_reason`).** `COVERAGE.md` shows for every row whether it has value-flow truth (a meaning entry) and, when it has none, one reason from a fixed set. The reason of a template or trap row is the `flow_reason` field of its row in `templates/<lang>/rows/<Kind>.json`; an `n/a` row has none of its own (its `n/a` reason is the reason). The set is small and closed (the table checker rejects any other value):

  | `flow_reason` | meaning |
  |---|---|
  | `no-value` | the row moves no value: nothing in its syntax carries a value from one place to another |
  | `same-path` | a value can only go through the same path as another row's flow (the other row's meaning entry already covers it) |
  | `nondeterministic` | the value that reaches the sink depends on an order the language does not decide (`select`, goroutines): no truth is written, as no deterministic one exists |
  | `trap` | a trap row that shows its trap in the fixtures of other rows (`fixtures`), so it has no fixture or flow of its own |
  | `todo` | a meaning entry is still to be written (the flow counterpart of the `todo` state) |
  | `n/a` | derived, not written: the row's state is `n/a` |

  A row has a meaning entry **or** a reason, never both and never neither (`table.CheckFlowReasons`); `harness coverage` fails otherwise.

Limits: the run proves a flow exists on some path; it cannot prove "no flow" for all inputs. Controls are therefore chosen so that the absence is by construction (the slot is overwritten or never read), and the check is only a sanity test.

## 5. Repository layout

The task's proposed layout is kept, with these additions. The row and meaning tables are one file per kind so that parallel template changes touch different files; the harness loads every file of a language, sorts rows by kind then variant (meaning entries by row), and rejects a file whose name is not the kind of its rows, a kind in two files, and any file that is not `<Kind>.json`:

```
grammar/<lang>/        lister (Go program for go and rust; Dart program for dart) and kinds.txt
templates/<lang>/      rows/<Kind>.json  (one file per syntax kind: its rows → template file + implicit_calls + fresh_process;
                                         a trap row's file is named after the trap, and it may name fixtures + grep instead of a template, §1)
                       meaning/<Kind>.json  (one file per syntax kind: value-flow meaning entries)
                       *.tmpl    (templates)
fixtures/<lang>/       generated (committed): <fixture-id>.<ext>, plus driver.<ext> generated per language. They hold the template's
                       code, the marks `t()`/`d()` and the entry probe `p()`, and no end-recording wrapper (§2.4)
truth/<lang>/          taken by running (committed)
harness/               generator, runner (DFS driver sources are generated from harness/rt),
                       coverage-table writer, `check` command (the CI entry)
COVERAGE.md            generated, git-ignored, published after merge (not committed)
docs/DESIGN.md         this
```

**Tool language.** The generator and harness are written in **Go (stdlib only)** for all three target languages. Reason: Go is already needed, `text/template` and `encoding/json` are in the stdlib, one language to maintain; the per-language runtime files (`rt`) are templates the Go tool writes out. The only non-Go sources written by hand are the Dart lister (needs `analyzer`) and the small `rt` runtime templates. Alternative: each language generates its own fixtures (Dart in Dart, …): more code in three toolchains, no gain. The generator must not depend on iteration order of any `map` (sort keys) or on the time/locale/host.

`COVERAGE.md` per row: kind, variant, `split` (`machine`/`hand`), `source` (`grammar`/`trap`), state (`template` / `nondeterministic` / `todo` / `n/a: <reason>`), fixture path, the count of `d()`/marks/implicit calls, and whether the row has value-flow truth (`yes (1 file, N flows)`, or `no: <reason>` with a reason of §4.1; the section's summary line counts rows with and without by reason, and `coverage.json` has the same counts per language under `flow`). `nondeterministic` is a template whose run-scope order the language does not decide (§2.1); it is counted apart from `template` and from `n/a` in the section's summary line, the category table and `coverage.json` (`counts.nondeterministic`), and the badges say it. `todo` is allowed until the last stage and must be 0 for the first goal (CI check `check --no-todo`, switched on at the end of the first goal). `n/a` without a reason fails the check, and so does a reason that is only "hard" / "complex" / "difficult" (a small denylist of words in the checker; the reviewer does the rest).

**Rows behind a language experiment.** An `n/a` whose syntax exists only behind an experiment flag (Dart `--enable-experiment=<flag>`) has a reason in the fixed form `experimental <flag>: <reason>`, `<flag>` being lowercase words joined by `-` (for example `experimental anonymous-methods: ...`); the table checker rejects any other reason that starts with `experimental`. `harness check-experiments -lang dart` (CI's `dart` job) takes every such flag and compiles `harness/experiments/dart/<flag>.dart` with `dart compile kernel`: it has to compile with `--enable-experiment=<flag>` (the sample is valid) and has to fail without it. If it compiles without the flag the check fails with "experiment <flag> is now part of the language: write templates for these rows".

## 6. CI

Workflow `ci.yml` gains jobs (the existing workflow stays; the Go job and a Dart lister-only job are added in stage 2, §10):

```
jobs:
  go:    runs-on ubuntu-latest   # actions/setup-go (go-version-file or pinned)
  dart:  runs-on ubuntu-latest   # dart-lang/setup-dart (pinned)
  rust:  runs-on ubuntu-latest   # rustup toolchain pinned in rust-toolchain.toml; components = ["rust-docs"] is listed there explicitly (the runner's profile may be minimal)
```

Each job (the three run in parallel) does:

1. `harness check-grammar`: run the lister, diff `kinds.txt`, check that the table covers it (goal 5), and that no `todo` remains (end of first goal).
2. `harness generate`: regenerate `fixtures/<lang>` and `git diff --exit-code fixtures/` (goal 4). `COVERAGE.md` is not committed (parallel pull requests kept conflicting on it): pull requests only check that `harness coverage -o <dir>` renders `COVERAGE.md` and `coverage.json` (per-language counts of `template`/`todo`/`n/a` grammar rows and trap rows, for the badges) without error; both are published after merge by `.github/workflows/pages.yml` (`harness coverage -site <dir>`: `index.html`, `COVERAGE.md`, `coverage.json`, and shields.io endpoint JSONs under `badges/`: `<lang>.json` for the grammar rows of a language, `<lang>-<category>.json` for each syntax category of its `groups` in coverage.json (statements, expressions, ...), and `<lang>-traps.json` for the trap rows; color thresholds in `harness/coverage/site.go`) to GitHub Pages.
3. Build and run the fixtures: `harness take-truth`, then `git diff --exit-code truth/` (goals 3 and 4). For Go, run it **twice** and compare (`-twice`, the default: determinism, catches ordering bugs without waiting for a diff). For Dart the determinism check is **one** take compared with the committed truth (`take-truth -lang dart -twice=false` once, then `git diff --exit-code truth/dart`), not two takes in CI: the take is the longest step of the job, and a nondeterministic fixture shows as a diff against the committed truth anyway.
4. The table-vs-run checks of §4.

Pinned toolchain versions live in the repo (`go.mod`/`go-version`, `.dart-version`/`pubspec.yaml` sdk, `rust-toolchain.toml`); renovate (already present) proposes bumps, with a package rule that **groups the Dart SDK and `analyzer` into one pull request** (and Go / Rust toolchain with their language version, §0.1), and **a bump PR is the event that makes goal 5 fail**: the lister output changes, the table lacks a row, the check fails. To also notice *before* a bump, a scheduled workflow (weekly) runs the lister against the **latest stable** toolchain and fails when the list differs; this is outside the 10 minutes budget (separate workflow `latest-stable.yml`, on `schedule` and `workflow_dispatch`; Go and Dart for now). It writes nothing and opens nothing: a failed run is the signal.

**Time estimate** (ubuntu-latest, 4 vCPU). These are estimates, not measurements; Stage 2 measures the Go job; the others are measured when their stage runs. The fixture count is the one of §4 (≈330 files, ≈1,600 functions per language at the end); the first version of this table undercounted it.

| Step | Go | Dart | Rust |
|---|---|---|---|
| toolchain setup (cached) | 0.3 min | 0.3 min | 0.5 min (rust-docs included) |
| lister + coverage check | <0.1 | 0.5 (`pub get`, analyzer parse) | <0.1 |
| generate + diff | <0.1 | <0.1 | <0.1 |
| compile fixtures | 0.5 (one package per fixture, parallel, `-gcflags=all=-l`) | 0.5 (one kernel compile of the driver, JIT) | 4–5 (one crate with ~330 modules / ~1,600 small functions, debug, no deps; incremental off) |
| run all sequences in-process (~1,600 functions × ~6 sequences ≈ 10k runs, ms each) | <0.3 (+ ~20 `fresh_process` × 0.05 s) | 0.7 (+ ~20 × 0.4 s) | 0.3 (+ ~20 × 0.05) |
| second run for determinism | ×2 of the two rows above | | |
| **total** | **~2.5 min** | **~3.5 min** | **~7–8 min** |

Longest job decides: **≈ 8 min** with a margin of 2 min. Rust is the long pole; mitigations if it grows: split fixtures into 2–3 crates (matrix), `-C debuginfo=1` (line tables only; enough for backtraces), `codegen-units` high, `-C link-arg=-fuse-ld=lld`. The determinism rerun can be limited to run-only (compile once).

## 7. Later work, kept in mind

- **Comparing with tools.** Truth is JSON Lines keyed by `fixture` and position; an adapter turns a tool's output (rivus first) into the same shape, and `harness compare` prints misses/extras per row. Positions use `file:line:col` relative to the fixture so adapters need no path mapping. Nothing in this design depends on a tool.
- **Performance benchmarks.** The generator is a function `kind-template + parameters → source`; the same text/template machinery can take a size parameter (`N` mutually recursive functions, depth `N` of nested structs, `N` interface implementations, `N` closures passed to one helper). The generator's output type should therefore be "a set of named sources" rather than "one file", and templates may use `{{range}}`. These fixtures would live under `perf/` and would not be committed generated (or committed at one small size).

## 8. Where the first goal is unrealistic or should be revisited

1. **"Every row `template` or `n/a`, no `todo`" over ~500 rows.** It is achievable only if rows are cheap. Rows like Dart `ExtensionTypeDeclaration`, Rust `async` blocks (need an executor: stdlib has none; fixtures would hand-write a minimal `block_on` with `std::task::Waker`/`Wake`, ~25 lines, and it is deterministic if the future never really parks) and Go `select` are costly. I suggest: reach "no unexplained `todo`" per language in the order of §10 and treat "no `todo` at all" as the end-of-stage goal, not a per-PR one.
2. **Reason-less `n/a` is checkable only superficially.** The checker can require a reason string; whether the reason is true (the kind really is not involved in flow or control) is a review question. Kinds such as Go `ChanType`/`StructType` and Dart `TypeAnnotation` are fine; kinds such as `Dart ParenthesizedExpression` or `Go ParenExpr` are not "involved in neither" in a strict sense (they only group), and I would mark them `template` with a one-line fixture showing that grouping changes nothing.
3. **Rust kind list is from the Reference, not from rustc** (§1.3). It lags and has no count for std macros. "Mechanically, no human picks" is therefore weaker for Rust.
4. **Dart kind list follows the `analyzer` version, not the SDK** (§1.2), so goal 5 ("a toolchain upgrade adds a kind, CI fails") holds for Dart only if the `analyzer` bump travels with the SDK bump (renovate groups, or one command in the harness that checks that the analyzer's `sdk` constraint admits the pinned SDK).
5. **Go call-site columns are not given by the runtime.** The approach relies on one call (or implicit-call construct) per line and restores the real column from the AST (§2.3). The restoration is a harness step that can be wrong if a template puts two constructs on one line; the generator checks that statically.
6. **Backtrace-based call observation in Rust is fragile.** The `Backtrace` text format is not a stable API; inlining, `#[inline(always)]`, and closures called inside std can move the attributed frame. Mitigation: debug build, a row-level assertion of every `implicit_calls` entry (§2.3), and a unit test of the frame parser against a few known fixtures. If this proves unworkable, the alternative is to write the *explicit* calls' positions with `#[track_caller]` + `Location::caller()` and to record the implicit ones by the callee's probe only (callee known, site unknown → `site: null`). I would ask the user then.
7. **Concurrency rows** (Go `go`/`select`/channels, Dart isolates/`Future`/`Stream`, Rust threads/`async`) have nondeterministic parts. The design forces one order where the language allows it and marks the rest `n/a` with the reason that the order is not decided by the language; that is a judgement the user should look at once per language.
8. **"Truth is never tailored to a tool" vs the 6-`d()` bound and K=2 loops**: the bound is a property of the benchmark, not of the language; loops with more than two iterations are not in the truth. This is by design but should be stated next to the truth (`_meta.json` does).
9. **Tooling versions are a moving target.** The versions here (go1.27.4, Dart 3.14.1, rustc 1.100.0) are the sandbox's; CI will pin its own; truth is therefore generated once on the CI platform (linux/amd64) and the committed truth must come from there. Developers on macOS will see platform diffs only if a fixture is platform-dependent (none should be); this is part of what the second determinism run checks.
10. **10 minutes**: fine on paper (~8 min, Rust the long pole, after recounting the variant functions) but unmeasured, and the margin is thin. Stage 2 measures the Go part.

## 9. Decisions

The open decisions of the first version of this design, with the user's answers (review of PR #4):

1. **Dart `analyzer` dependency (§1.2):** add it. Renovate groups the Dart SDK and `analyzer` updates into one pull request.
2. **Rust kind source (§1.3):** A, the Rust Reference grammar. The std macros may be written by hand, as `source: trap` rows (§1).
3. **Tool language (§5):** Go stdlib for the generator and harness. (As recommended.)
4. **In-process exploration with `fresh_process` exceptions (§2.1).** (As recommended.)
5. **`assert` in Dart (§2.4):** asserts on as primary truth, both recorded when they differ. (As recommended.)
6. **Order of work:** Go first; see §10 (this changes the first instruction, which had Dart in stage 2).

## 10. Stages

| Stage | Content |
|---|---|
| 1 | This design. |
| 2 | **Go, about 10 control-flow syntax kinds end to end** (lister, table, generator, harness, truth, CI job; for example `if`, `for`, `range` variants, `switch`, type switch, `defer`, `goto`/labels, `break`/`continue`, `return`), which measures the CI time. In the same stage, **only the Dart lister** (with the `analyzer` dependency) runs in CI and writes `grammar/dart/kinds.txt`, to learn early whether the analyzer can enumerate the kinds and how many there are. No Dart fixtures. |
| 3 | Dart, finished (table, fixtures, truth, CI). |
| 4 | The rest of Go: the remaining kinds, and **Go's value flow** (the meaning tables for Go, the flow variants and `flow.jsonl` truth, and the run check of §4, done like Dart's in stage 3). |
| 5 | **Rust, end to end on about 10 control-flow kinds**: the lister from the Rust Reference in `rust-docs`, `rt.rs`, the harness's Rust support, fixtures and truth for those kinds, and the Rust CI job with its time measured. This is the same shape as stage 2 for Go. The review looks at the risks in §8: backtrace format, columns, the lister, CI time. |
| 6 | Rust expressions, statements and patterns. |
| 7 | Rust items, types and traits; closures and iterator adapters; `async`; the std macro traps (`source: trap`). Rust has no `todo` left. |
| 8 | Rust's value flow: meaning tables, flow truth and the run check. |
| 9 | Close the first goal: check across the three languages that the formats and DESIGN.md match the code, the total CI time, and the end conditions of the first goal. |

Go's value flow is built in stage 4, not in stage 2: stage 2 gives Go control flow and observed calls only. Each stage starts only after the user reviews the previous one.
