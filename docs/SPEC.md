# rivus-bench: the specification

This is the contract between the benchmark and a tool that reads its truth: where the truth is, what a row says, how rows are named, how versions change, and how to use the scale generators. How the truth is taken is in the doc comments of the code (`harness/truth`, and each language's driver package).

## Where to start

1. Pin a tag (`v0.x.y`) or a commit SHA, as the README says. The truth of one version never changes.
2. Read `truth/<lang>/_meta.json` for the toolchain the truth was taken with, then `truth/<lang>/*.{cfg,calls,flow}.jsonl` (§2). `fixtures/<lang>/<fixture-id>/` has the programs.
3. Turn your tool's output into the same shape (positions are `file:line:col` relative to the fixture file) and compare per row. Rows are told apart by their keys (§5).
4. For performance, use `perf/` and the scale generators (§9). For rows inside a context or a larger program, use `combos/` and `programs/` (§8).
5. When you move to a newer version, read the truth-diff in its release body (§6).

## 1. Layout

```
fixtures/<lang>/<fixture-id>/   generated programs (fixture.<ext>, a driver, and for Rust Cargo.toml)
truth/<lang>/                   the truth of the fixtures, taken by running them (§2)
stdlib/<lang>/                  std functions, one fixture per kind (§10)
combos/<lang>/                  one row's syntax inside a context (argument direction; return/ for the return direction, xmod/ for a callee in another module, async/ for a body that runs in an async or concurrent callee, dyn/ for a callee reached by a dynamic call) (§8)
programs/<lang>/                synthetic programs with several sources and sinks (§8)
axes/<lang>/                    pairs of a flow and its control, by axis of the value flow (§11)
codegen/<lang>/                 code made by the language's own generators and macros (§12)
perf/<lang>/<shape>/<size>/     small scale programs with truth (§9)
release/                        key-changes.json (§5) and reasons.json (§6)
```

`<fixture-id>` is `<kind>--<variant>`, lower-cased and normalized to `[a-z0-9-]` (`rangestmt--map`). A **kind** is a syntax kind of the language (Go `go/ast` nodes, Dart analyzer AST nodes, Rust Reference grammar productions) or a trap. A row of the coverage table is a kind and a variant; its id is `<lang>-<kind>--<variant>`.

The truth does not depend on the platform; it is taken on CI (linux/amd64). A fixture's truth is what running it gave, never what a tool finds.

## 2. The truth files

JSON Lines: one object per line, keys sorted, `\n` line ends, no whitespace, UTF-8, lines sorted, no timestamps, no absolute paths. Positions are `file:line:col` relative to the fixture file, always with a real column.

```
truth/<lang>/<fixture-id>.cfg.jsonl
truth/<lang>/<fixture-id>.calls.jsonl
truth/<lang>/<fixture-id>.flow.jsonl
truth/<lang>/_meta.json
truth/dart/_bodiless_ctors.json
```

**`_meta.json`** records the toolchain and generator settings, so a diff caused by an upgrade is visible:

```json
{"asserts":null,"flow_sources":[-1,6,-37,1000],"k_loop_bound":2,"lang":"go","lang_version":"go1.27","max_d":6,"schema":1,"toolchain":"go1.27.5"}
```

Every language has `asserts` (`null`, or `"enabled"` for Dart: the truth is taken with `assert` on), `flow_sources` (the source values of the flow check), `k_loop_bound` (a loop in a fixture runs at most this many times), `lang`, `lang_version` (the Go `go` line, the Dart SDK lower bound, the Rust edition), `max_d` (decisions per run), `schema` and `toolchain`. Rust also has `edition` and `overflow_checks` (the fixtures are built in debug with overflow checks on, so the cfg of some rows depends on it).

### 2.1 cfg

`*.cfg.jsonl` has one line with `"scope":"run"` (the whole run, from the fixture's entry function `func`), then one `"scope":"func"` line for each function called in some run, sorted by function id. Each has an array of runs:

```json
{"fixture":"typeswitchstmt--basic","func":"fixture.go:12:6 f","runs":[{"d":[[false]],"end":"return","marks":[1,2,5]},{"d":[[true]],"end":"return","marks":[1,3,5]}],"scope":"run"}
```

A fixture calls `t(n)` to leave a mark and `d()` to take a decision; the runtime walks every decision sequence, and a run is one distinct execution (key: `marks` and `end`), sorted by `(marks, end)`. In the `run` line `marks` is the whole-run sequence (called functions' marks included). In a `func` line one run is one activation (one call) of that function: `marks` is that call's own marks and `end` is how that call ended. `end` is `return`, `panic`, `throw` (Dart, Rust: an uncaught exception), or in Go `goexit` and, for an activation only, `blocked`. `d` (the decision sequences that made the run) is for debugging, not part of the comparison.

Other fields: `fixture`, `func`, `scope` and `runs` always; `order` (`forced`) on a fixture whose template forces one order of concurrent steps; `modes` (Dart `run` line: `{"asserts":[runs],"no_asserts":[runs]}`, only when the two differ; the `func` lines are the asserts run); `activations` (`joined`: a function with a nested activation of itself, recursion, has the whole-run joined sequences and no `end`); `choices` (Go; below); and, on the one `run` line of a `nondeterministic` row, `omitted` (`nondeterministic`) in place of `runs`: the interleaving of the run is up to the scheduler, so only the `func` lines and the calls are truth.

`choices` (Go, the `func` line of the function that holds the `select` of a nondeterministic row with a `ready` set): `[{"site":"fixture.go:13:2","possible":[1,2]}]`: `site` is the `select` keyword and `possible` the sorted ids of the cases the language may take.

### 2.2 calls

`*.calls.jsonl` has one line per distinct `(site, callee, implicit, stmt)`:

```json
{"callee":"fixture.go:20:6 g","fixture":"deferstmt--basic","implicit":true,"kind":"defer","site":"fixture.go:14:2","stmt":"fixture.go:9:2"}
{"callee":"fixture.go:30:6 T.String","fixture":"basiclit--stringer","implicit":true,"kind":"tostring","site":"fixture.go:41:2","via":"std","via_entry":"fmt.Println"}
```

Only edges whose **callee is a function defined in the fixture** are rows. A call into the standard library is not a row of its own.

- `callee` is `<pos> <name>`; the position makes each id unique.
  - Go: `<name>` is `g` or `T.String` for a declaration, `func-lit` for a function literal (`<pos>` is the `func` keyword), `range-body` for the body of a range-over-func loop (`<pos>` is the `for` keyword; the edge to it has the `yield(...)` call as its site).
  - Dart: `<pos>` is the declaration's name token (a named constructor: the name after the dot; an unnamed one: the class name; an operator: the `operator` keyword; a getter or setter: its name). `<name>` is `f`, `T.m`, `T.named`, `T`, `T.+`, `T.[]`, `T.v`, or `func-lit` for a closure.
  - Rust: `<pos>` is the first whole-word token of the declaration as the template set it; `<name>` is `f`, `T::m`, ...
- `site` is the position of the call in the caller. A call made by the runtime has the site the language reports (§3).
- `implicit` is `true` when the source has no call expression for that callee at the site. A call through a closure-valued variable, loop variable, parameter, field or element, `f(x)`, `(self.f)(x)` or `fs[i](x)`, is written in the source as a call, so it is explicit, whatever function the value holds. `kind` names the implicit call (§3) and is absent for explicit calls.
- `stmt` is the position of the statement that caused an implicit call, when the site is not it (§3 lists it per kind). A deferred call and an explicit call of the same function at the same site are two lines, told apart by `implicit` and `stmt`.
- `via` is `"std"` when the immediate caller is in the standard library; `site` is then the nearest fixture frame. `via_entry` is the std function the fixture called to get there, as the source writes it (`sort.Slice`, `List.sort`, `Iterator::count`), never a runtime-internal name. `via_syntax` (Dart, Rust; instead of `via_entry`, only with `via`) names the syntax that called into std when the source calls no API: Dart `interpolation`, `sync-star-iteration`; Rust `for-iteration`, `try-operator`, `comparison-operator`, `derive`.
- `order`, `modes` as for cfg. `derived` (Dart only; `"static"` for a call read from the source, see below, or `"site"` for a row of the combos set whose call was observed but whose site was not: see "Dart's contexts" in §8).

**Dart constructors without a body.** A run cannot observe a call to a constructor with no body (the implicit default constructor, `Box();`, an initializer-list-only one, a mixin application's forwarding constructors, an extension type's representation constructor, a primary constructor with no body). Their declarations are listed in `truth/dart/_bodiless_ctors.json`, a sorted array of `{"fixture","line","col","type","name","kind"}` (`kind`: `implicit-default`, `bodiless`, `initializer-list`, `mixin-application`, `extension-type-representation`, `primary`, `primary-initializer-list`; the position is what a callee id would use). Calls to them are rows with `"derived":"static"`: they are read from the source, not observed, and may include a call in code that the run never reaches, so a row is not proof that the call ran. A tear-off of such a constructor gets no row.

### 2.3 flow

`*.flow.jsonl` has one line per `(source, sink)` pair, i.e. per variant function (`func`) in the fixture file:

```json
{"fixture":"ifstmt--basic","flow":true,"func":"flow_if_then","id":"if-then","implicit":false,"sink":"fixture.go:10:7","source":"fixture.go:8:9","type":"int"}
{"fixture":"ifstmt--basic","flow":false,"func":"ctrl_if","id":"if-control","implicit":false,"sink":"fixture.go:16:7","source":"fixture.go:15:9","type":"int"}
```

- `flow:true` rows are flows: the sink's value changes when only the source's value changes, over every value of `flow_sources` and every decision sequence. `flow:false` rows are **controls**, samples of a non-flow (the source is in a slot that does not reach the sink); a control is not a list of all non-flows.
- `implicit:true` marks a flow through control dependence (a branch on the source decides the sink). Implicit flows stay in the truth; a tool may choose not to track them, but a comparison then reports the miss.
- `type` is `"int"` or `"string"`: the type of the value the source produces and the sink records. `sink_type` is present only when the sink's type differs from `type` (a string source with an int sink, e.g. a comparison, or the other way round) and never equals `type`. A flow row without `type` is an error.
- `id` names the flow in its meaning entry (§4); `func` is the variant function.
- A Rust, Go or Dart fixture that is not listed as having flow truth has a `flow_reason` instead (§4).

## 3. Implicit-call kinds

`kind` of an implicit call, with the `site` and `stmt` it has. A row of the coverage table lists the kinds its template triggers (`implicit_calls`); for a fixture the check goes both ways: every observed implicit call must be claimed by a listed kind, and every listed kind must be observed. In combos and programs (§8), a listed kind that the run does not observe is allowed; an observed implicit call that no listed kind claims fails there too.

**Go** (`site`: the line the runtime reports, with the column restored from the AST).

- `defer`: a deferred call; `site` is where it ran (the function exit), `stmt` the `defer` statement.
- `go`: the first frame of a goroutine; `site` is the `go` keyword, no `stmt`.
- `range-func`: the iterator of a range-over-func loop, called at the loop line.
- `var-init`: a call in the initializer of a package-level `var`; `stmt` is the value spec.
- `init-func`: a `func init()`; `site` is its declaration. `import-init`: the `init` of a package the fixture imports; `site` is the import.
- `tostring`: `String()` (or `Error()`) called from std (`fmt`); `via: std`.
- `std-callback`: a fixture function that std calls (`sort`, `slices`, `errors`, `strings`); `via: std`, `via_entry` the std function.

**Dart** (no `stmt` unless said).

- `lazy-init`: the initializer of a `late`, top-level or static variable; `site` is the first read, `stmt` the declaration.
- `getter`, `setter`, `call`, `operator`: `site` is the expression the stack reports (the name, the `(` of `call`, the operator token).
- `pattern-getter`: a field of an object pattern; `site` is the `:`.
- `tostring`: `site` is the interpolated literal; `via: std`, `via_syntax: interpolation`.
- `std-callback`: a fixture function the SDK calls (`List.forEach`, a comparator); `via: std`, `via_entry` the SDK method.
- `sync-star-iterate`: the body of a `sync*` generator run by a `for-in` (`via: std`, `via_syntax: sync-star-iteration`). `await-for`: an `async*` body run by `await for`. `yield-star`: an `async*` body run by `yield*`. `await-std`: an `async*` body started by an SDK stream consumer (`via: std`, `via_entry: Stream.toList`). Calling a generator is not an edge; the consumer's is.
- `super-ctor`: the implicit `super()` of a generative constructor; `site` and `stmt` are the constructor's name in its declaration (or the class name).
- `redirect-ctor`: the target of a redirecting factory; `site` is the creation expression.

**Rust**: the table below (`site`/`stmt`/`via` fields as in §2.2). A call through a closure-valued variable, loop variable, parameter, field or element, `f(x)`, `(self.f)(x)` or `fs[i](x)`, is written in the source as a call, so it is explicit, whatever function the value holds.

### Rust implicit-call kinds

| kind | the call | `site` | `stmt` | `via` / `via_syntax` / `via_entry` |
|---|---|---|---|---|
| `for-into-iter`, `for-next` | `IntoIterator::into_iter`, `Iterator::next` of a fixture type, called by the desugared loop | the iterable of the loop | its `for` keyword | none |
| `for-iter-callback` | a fixture function a std iterator adapter calls from the loop's `next` | the iterable | its `for` keyword | `std` / `for-iteration` / none |
| `try-from` | the `From::from` that `?` calls | start of the operand | the `?` | `std` / `try-operator` / none |
| `fmt` | `Display::fmt` / `Debug::fmt` of a fixture type, called by a formatting macro (`println!`, `format!`, `write!`, `panic!`, `dbg!`, `assert!`, ...) | start of the macro invocation | same | `std` / none / the macro's path (`std::println`) |
| `thread-spawn`, `thread-scope` | the function a spawned thread runs (`thread-scope`: also the closure of `scope`) | the name of the call | same | `std` / none / `std::thread::spawn`, `std::thread::scope` |
| `clone` | `Clone::clone` of a fixture type, called for `vec![x; n]` | the macro invocation | same | `std` / none / `std::vec` |
| `macro-eq` | `PartialEq::eq` called by the expansion of `assert_eq!` / `assert_ne!` | the macro invocation | same | none |
| `std-callback` | a fixture closure or function std runs (`fold`, `for_each`, `count`, `sum`, `collect`, `sort_by`, `Option::map`, ...) | the call that runs it | none | `std` / none / the std function |
| `async-poll` | the body of an `async fn` or block, polled by the fixture's executor | the `poll(` call in `block_on` | none | none |
| `await-poll` | a future written in the fixture, polled by an `.await` | the `await` keyword | none | none |
| `op-binary`, `op-compound`, `op-unary`, `op-deref`, `op-comparison` | the `std::ops` / `std::cmp` impl of a fixture type | start of the expression | the operator | none, or `std` (`!=`, `<`, ...) |
| `op-index` | `Index::index` / `IndexMut::index_mut` | the `[` | the `[` | none |
| `auto-deref` | `Deref::deref` / `DerefMut::deref_mut` for `w.f`, `w.m()` | start of the expression | the `.` | none |
| `derive` | the `clone`, `eq`, `fmt` (and `partial_cmp`, `cmp`, `hash`, `default`) of a field type, called by code `#[derive(..)]` writes | the field (`Debug`: the `Debug` in the attribute) | the trait in `#[derive(..)]` | none, or `std` / `derive` / none for `Debug` |
| `drop` | `Drop::drop` of a fixture type | the end of whatever owned the value (`}`, `;`, the start of `place = new`, the end of a block's tail expression), or the `drop(x)` call | the site | none; `std` and `std::mem::drop` for `drop(x)` |
| `alloc`, `dealloc` | `GlobalAlloc::alloc` / `dealloc` of a `#[global_allocator]`, called by std | the line that allocates or frees (`Box::new`, `drop(b)`) | same | `std` / `std::boxed::Box::new` or `std::mem::drop` / none |
| `macro-expansion` | a call a `#[collapse_debuginfo(yes)]` macro's transcriber writes | the invocation | the site | none |
| `proc-macro-derive` | a call the code of a derive macro (crate `pm/`) writes | the macro's name in `#[derive(..)]` | the site | none; for the `fmt` of a field that the derive's output writes with `write!`: `via: std`, `via_entry: std::write` |
| `asm-call` | a function an `asm!` block calls through `sym f` | the start of `asm!(` | same | none |
| `extern-symbol` | a `#[no_mangle]` definition called through an `extern "C"` declaration | the start of the call | same | none |

Inline-assembly rows (x86_64) have their truth taken on CI (linux x86_64) only: a machine that is not x86_64 (a Mac) cannot run `asm!`, and its take leaves their committed truth as it is. The rows whose truth is taken on CI only are exactly the rows with `arch`. To add or change such rows:

1. Which rows: exactly the rows with `arch`: the `inline-assembly.*` rows of the template tree, and the combos cells (`rust-<fixture>@<ctx>`, in every combos tree) whose fixtures contain `asm!(`, which carry the `arch` of their base row in `coverage.json`. `truth-diff` compares `arch` as a field. Generate their fixtures locally and push them without truth.
2. CI's "Check the Rust truth" step (and the combos jobs) takes them. In the `rust` job of a pull request this happens before `-verify-inputs`, for every `arch` fixture whose own hash moved (a change of the resolver or of a flow file moves the hash of every fixture, and a Mac cannot refresh the `arch` ones), or for all of them when the `shared` hash moved. It fails because the tree differs from the commit. The log then holds the patch that makes it match, between `-----BEGIN PATCH-----` and `-----END PATCH-----` (gzip, base64).
3. Read it from the log: `gh run view <run> --log-failed | scripts/ci/apply-patch-from-log.sh`. It runs `git apply --index`, so the changes are in the working tree and also staged; check with `git status` that only the expected rows' files changed.
4. Commit the result and push. The next CI run takes the rows twice (the determinism check) and compares them with the commit: no diff means the committed truth is what CI takes. That run is the check. Nothing is copied by hand, and no workflow or secret is involved.

## 4. Flow: how a row's value flow is described

A row's flow truth comes from a **meaning entry** (`templates/<lang>/meaning/<Kind>.json`): named slots, and a list of flows `{"id","from","to","via","implicit"}`. For each flow there is a positive variant function (`flow_<id>`), and per entry a control (`ctrl_1`, id `ctrl-1`; an entry with both int and string flows also has `ctrl_2`, `ctrl-2`).

### `via`

Why a value moves, a closed set (a flow row's meaning entry has one; the truth row does not carry it):

<!-- via-values -->
- `asm-in` — an `in` operand of an `asm!` block (Rust, x86_64 only)
- `asm-out` — an `out` operand of an `asm!` block, written into a place (Rust, x86_64 only)
- `assert` — a value that passes through a type assertion or a type switch
- `assign` — a copy or move to a variable or place, also a pattern binding by value
- `call` — an argument passed to the parameter of a callee
- `call-arg` — an argument of a method call, whose receiver has its own flow (`receiver`)
- `capture` — a variable captured by a closure
- `channel` — a value sent through a channel (`send` / `recv`)
- `compare` — a value that decides or is carried by a comparison
- `control` — a control dependence: the value decides which branch runs (an implicit flow)
- `conversion` — a type conversion of the value
- `deref` — a read or write through a pointer or a reference
- `elem` — an element of an array, slice, list or map value
- `fallthrough` — the value that reaches the next case or statement when nothing else takes it
- `field` — a field of a struct, record or object
- `format` — a value formatted into a string (`println!`, `format!`)
- `future` — the output of a future, at its `await`
- `index-select` — an index or key that selects which element a read returns
- `interpolation` — a value interpolated into a string
- `join` — the result of a thread or task that is joined
- `key` — a map key that reaches the variable `range` gives for it
- `macro-arg` — the tokens of a `macro_rules!` argument pasted where the transcriber uses it
- `operand` — an operand of an operator, `++` or `--`
- `receiver` — the receiver of a method call
- `recover` — the value of a `panic` that `recover()` returns
- `return` — the value returned from a callee to its caller
- `std-call` — a flow through one call of a standard-library function (the rows of `stdlib/`, §10, and the operation rows such as `map-value-write`, which also carry `via: std-call`)
- `std-callback` — a flow through a function that the standard library calls (a closure, a comparator)
- `throw` — a thrown value that reaches its handler
- `tostring` — a value converted to a string by a `String()` / `toString()` / `Display` method
- `variant` — the payload of an enum variant (`Some(v)`, `Ok(v)`)
<!-- /via-values -->

### What the flows mean

- Variables, arguments, results, arrays and structs are copied (`assign`, `call`, `return`); pointers, slices, maps, channels and captured variables are shared (`deref`, `elem`, `field`, `capture`). Rust moves a non-`Copy` value: the flow is the same and the old name is dead.
- A map key reaches the variable `range` gives for it (`key`); a key that selects which entry a read returns is an implicit flow `index-select`, written only where the run shows the sink change.
- A comparison result is an explicit flow (`operand`, `call`, `compare`); a flow is implicit only where the code branches on the result before the sink.
- Value flow through `Drop::drop` is `via: deref` and `implicit: true`.
- `fresh_process` (a meaning entry field) is for a value that is set once per process (a package-level or lazy initializer): the flow check runs each variant of the entry in a process of its own for each source value, so one run does not hide another.
- Flows across two live threads, or an order the language does not decide (`select` with several ready cases), have no truth (`nondeterministic`).

### `flow_reason`

A coverage row with a meaning entry has flow truth; a row without one has exactly one reason from a closed set (a row never has both, never neither):

| `flow_reason` | meaning |
|---|---|
| `no-value` | the row moves no value: nothing in its syntax carries a value from one place to another |
| `same-path` | a value can only go through the same path as another row's flow (the other row's meaning entry already covers it); the row names those rows in `flow_same_as` |
| `nondeterministic` | the value that reaches the sink depends on an order the language does not decide (`select`, goroutines): no truth is written, as no deterministic one exists |
| `trap` | a trap row that shows its trap in the fixtures of other rows (`fixtures`), so it has no fixture or flow of its own |
| `todo` | a meaning entry is still to be written (the flow counterpart of the `todo` state) |
| `n/a` | derived, not written: the row's state is `n/a` |

`no-value` and `same-path` rows have a non-empty `reason` saying how the value moves or why none does. The 12 Rust `no-value` rows of v0.1.0 have no reason text, so `harness coverage` warns when it reads that tree. The warning is permanent: a released tree is never changed. Dart `ThrowExpression#uncaught` is `no-value`: an uncaught error ends the run, so no later read gets the thrown value.

### `string_reason`

A row with flow truth also has string flows (`type: string`: concatenation, slicing, formatting, interpolation, `strings.*`, `String` methods), unless the syntax has no meaning for strings:

| `string_reason` | meaning |
|---|---|
| `int-only` | the syntax has no meaning for strings (arithmetic, bitwise, comparison, numeric literal, `++`/`--`, numeric cast...); the row's `reason` says why |

A string source returns `"src"` followed by the decimal source value (`src-1`, `src6`, `src-37`, `src1000`). The coverage shows `string: yes (N flows)`, `string: no: <string_reason>` or `string: todo`.

**Async combos (§8).** A flow check of an async fixture works by value, as every flow check does, with the sink under a mutex; the template calls the sink exactly once, from the reader, after it has synchronized. A flaky row is a defect of its template and is fixed there, never dropped.

## 5. Row ids

A user who keeps a baseline needs to know which row of the new version is a row of the old one. Every kind of truth has a key:

| kind | row | key | position in the key? | compared fields (all but the key) |
|---|---|---|---|---|
| flow | one `(source, sink)` per variant function | `lang`, `fixture`, `id` | no | `flow`, `implicit`, `type` (absent = `int`), `sink_type`, `func`, `source`, `sink` |
| calls | one `(site, callee, implicit, stmt)` | the **shape** `(lang, fixture, callee name, implicit, kind, via, via_entry, via_syntax)` (the callee id without its position, and whether `stmt` is present) and the **rank** among equal shapes by position | the exact key `(lang, fixture, site, callee, implicit, stmt)` yes, the shape no | `kind`, `via`, `via_entry`, `via_syntax`, `order`, `modes`, `derived` |
| cfg | one line per run (`scope: run`) and one per called function (`scope: func`) | `(lang, fixture, scope, name)` and the rank among equal names | the exact key has `func` (`<pos> <name>`) | `runs` (the set of `(marks, end)`), `activations`, `choices`, `modes`, `order` |
| bodiless list | one constructor of `_bodiless_ctors.json` | `fixture`, `kind`, `name`, `type` | no | `line`, `col` |
| `_meta.json` | one per language | `lang` | no | every key |
| perf | one `(source, sink)` of a scale program; one `meta.json` per program | `lang`, `shape`, `size` (the directory `n3`, `n12`, `n12-p3`), `id` (`<lane>-<source id>-<sink id>`) | no | as flow; `counts`, `toolchain`, ... |
| combo-flow, combo-calls, combo-ret-flow, combo-ret-calls, combo-xmod-flow, combo-xmod-calls, combo-async-flow, combo-async-calls, combo-dyn-flow, combo-dyn-calls, combo-nest-flow, combo-nest-calls | rows of `combos/` (§8) | flow: `lang`, `fixture`, `id` (`<flow id>--<ctx>`, `<flow id>--<ctx>--ret`; `--xmod` and `--xwork` in `combos/<lang>/xmod/`; the async contexts, with `--ret` for the return direction, in `combos/<lang>/async/`; `--<outer>+<inner>` in `combos/<lang>/nest/`); calls: shape and rank, where the shape carries the `ctx` and the direction of a combo row (a context added to a fixture does not change the count of the other contexts' shapes, so their rows are `moved`, not `removed`) | no | as flow and calls, plus `ctx`, `dir`, `hops` |
| prog-flow, prog-calls | rows of `programs/` (§8) | flow: `lang`, `fixture`, `id`; calls: shape and rank (the scenario is part of it) | no | as flow and calls, plus `reason`, `hops`, `ctxs`, and for prog-flow `axis` and `shared_pair` |
| axis-flow, axis-calls | rows of `axes/` (§11) | flow: `lang`, `fixture` (`<axis>--<variant>`), `id` (`<type>--flow`, `<type>--ctrl`); calls: shape and rank | no | as flow and calls, plus `axis`, `variant` and `pair` for axis-flow |
| codegen-flow, codegen-calls | rows of `codegen/` (§12) | flow: `lang`, `fixture` (`<shape>--<mechanism>`), `id` (`<type>--flow`, `<type>--ctrl`; `<type>--<key>--flow`, `<type>--<key>--ctrl` for `encode` and `decode`); calls: shape and rank | no | as flow and calls, plus `shape`, `mechanism`, `pair`, `key` (keyed shapes) and `gen` for codegen-flow |
| std-flow | one variant of a `stdlib/` kind (§10) | `lang`, `fixture` (the kind), `id` (`<lang>-stdlib-<func>[@<operand>]`); there are no std calls rows | no | as flow, plus `std_func`, `std_kind`, `std_pkg`, `carry`, `verbatim`, `value_dependent` |
| coverage | one row of the coverage table | `id` = `<lang>-<kind>--<variant>`; a combo cell `<lang>-<fixture>@<ctx>` (`:ret` for the return direction; `@xmod` and `@xwork` for the other-module contexts; `@<ctx>` and `@<ctx>:ret` for the async and dyn contexts of §8); a program `<lang>-prog-<name>`; an axes cell `<lang>-axis-<axis>--<variant>`; a stdlib cell `<lang>-std-<kind>--<func>` (§10); a codegen cell `<lang>-codegen-<shape>--<mechanism>` (§12) | no | `state`, `reason`, `flow`, `string`, ... |

`truth/rust/_inputs.json`, `*.inputs`, `grammar/`, `fixtures/` and the `d` and `choices` debugging fields are not compared.

**A row's key does not change unless its meaning changes.** Its positions, the text of its fixture, its verdict (when the verdict was wrong) and its other fields may change; its `id`, its fixture id and its callee names do not.

- The meaning changed when a flow or perf row's variant now tests another syntax or another path, a calls row's callee is another function, or a fixture row is split or merged. The old key then goes away and a new one comes, and the removal is listed in `release/key-changes.json`: a JSON array of `{"kind","lang","fixture","pr","reason"}`, plus `"id"` for a single flow or perf row (without `id` it covers the whole fixture; for `coverage`, `lang` and `fixture` give the id `<lang>-<fixture>`). Entries are kept for ever, as the log of key changes. An entry for a base fixture also covers its combo rows.
- The meaning did not change when a row only moved, its fixture text changed or a verdict was corrected. The key stays, and the report says `moved` or `verdict`.
- `harness truth-diff -check-keys -old <latest tag> -new WORKTREE -allow release/key-changes.json` fails when a key that the latest tag has is missing from the tree and not allowed.

## 6. Versions and truth changes

Versions are semver. **A version that changes the truth is at least minor; any other version is a patch. The major version is not raised for now** (the project stays at `v0.x`).

A change that only bumps the toolchain does not change the truth: a `fields` change of a `_meta.json` row, or of a perf `meta.json` row that touches only `toolchain` and `lang_version`, is a patch. Any other perf `meta.json` key (`complete`, `types`, `counts`, ...) describes the truth, and a change of it is minor.

A toolchain bump moves every place that records the toolchain, and CI checks that they agree (`scripts/ci/check-meta-pins.sh`): the pin (`toolchain` of `go.mod`, `sdk:` of `.github/workflows/ci.yml`, `channel` of `rust-toolchain.toml`), the `_meta.json` of each tree (`truth`, `combos`, `axes`, `programs`, `stdlib`), and the `meta.json` of each committed program of `perf/<lang>/` (regenerate it with `harness gen-scale -committed -lang <lang>`, or the scale diff fails).

What changed between two versions is computed from git, not written by hand:

```
harness truth-diff -old <ref> -new <ref> [-root .] [-format json|md] [-o file]
                   [-kinds <kind>,...] [-lang go,dart,rust]
                   [-reasons release/reasons.json]
harness truth-diff -check-keys -old <ref> -new <ref> [-allow release/key-changes.json]
harness truth-diff -digest -new <ref> [-format json|md]
```

`<ref>` is a tag, a SHA, a branch, or `WORKTREE`. `-kinds` takes the kinds of §5: `flow`, `calls`, `cfg`, `lists`, `perf`, `coverage`, `std-flow`, `combo-flow`, `combo-calls`, `combo-ret-flow`, `combo-ret-calls`, `combo-xmod-flow`, `combo-xmod-calls`, `combo-async-flow`, `combo-async-calls`, `combo-dyn-flow`, `combo-dyn-calls`, `combo-nest-flow`, `combo-nest-calls`, `prog-flow`, `prog-calls`, `axis-flow`, `axis-calls`, `codegen-flow` and `codegen-calls`; with none, all. The JSON output has sorted keys, so two runs give the same bytes. The exit status is 0 whatever the changes, 2 for a usage error, 1 for a read error or (with `-check-keys`) a lost key.

**Change classes** (for each key of §5, in new against old):

| class | meaning |
|---|---|
| `added` | the key is in new and not in old |
| `removed` | the key is in old and not in new, after pairing |
| `moved` | the same row with only its positions different (`source`, `sink`, `site`, `stmt`, a hop's call site and the position in its callee id, the position in a callee or function id, `line`, `col`). Calls and cfg rows are paired by shape and rank when old and new have the same number of rows of the shape; otherwise every unpaired old row is `removed` and every unpaired new row `added`, all marked `ambiguous` |
| `verdict` | a flow row's `flow`, `implicit`, `type` or `sink_type`; a cfg line's `runs`; a coverage row's `state`, `flow` or `string` |
| `fields` | any other compared field differs |

**Reasons.** Each change has a reason: `new-syntax`, `new-variant`, `new-program`, `template-fix`, `method-change`, `toolchain-update`, `positions`, or `unknown`. `moved` is `positions`; an added fixture or coverage row is `new-syntax`; an added perf row, combo row or program is `new-program`, except that an added row or cell of the axes set (§11) or of the codegen set (§12) is `new-variant`; an added row or cell of the `xmod`, `xwork` or an async context (§8) whose base fixture is in the old tree's `combos/<lang>/fixtures` (for a coverage cell, also a fixture with truth in the old tree, whose `pkg` cell is `n/a` or `todo`) is `new-variant` (they are new contexts of fixtures that exist; `-check-keys` needs no entry for them, as they only add); an added flow row in an existing fixture is `new-variant`; a coverage cell that exists in both trees and only grew (its `rows` count went up, or its `carry` set gained values, with nothing removed and no verdict change) is `new-variant`, or the class of a `Truth-Reason` trailer of the newest pull request that touched the kind's stdlib truth (for a cell that is not a stdlib cell: the files of the cell, as for any other change) (any other change of a coverage cell field, a shrinking count or a lost carry value is not covered by this rule); when the pull request that touched the cell's own files names no class, a coverage cell that changed in any way, in a fixture whose rows (calls, flow, cfg, ...) also changed in the same diff, takes the class of the pull request that changed those rows (its `Truth-Reason` trailer, else its title), before the grown-cell rule; when several pull requests with different classes, or one that names no class, changed those rows, the cell keeps the other rules (moved rows are not counted); a change in a language whose `toolchain` or `lang_version` changed is `toolchain-update`; otherwise the reason comes from the pull request that last touched the row's files (a `Truth-Reason: <class>` trailer, else the title's `fix` ⇒ `template-fix`, `feat` ⇒ `method-change`). `release/reasons.json` overrides all of these: `[{"pr": 407, "class": "method-change"}, {"kind": "flow", "lang": "dart", "fixture": "adjacentstrings", "id": "joined", "class": "template-fix"}]`. `unknown` is not an error; the report counts it. In the JSON report, an `added` change from a coverage cell that was filled carries `old` and `new` (the cell before and after); an `added` row from pairing does not.

**Digests.** The digest of a kind is the SHA-256 of its rows sorted, each as its position-free identity and every field but the positions. If two versions have the same digest for a kind, nothing of that kind changed except positions.

**Reading a release.** The release body has, for each kind (calls, cfg, coverage, flow, lists, perf, and the combo and program kinds), the counts of rows `added`, `removed`, and `changed` split into `moved`, `verdict` and `fields`, the reason, and the first 12 hex digits of the digest of the new version. Rows added only: a baseline can be extended. Rows removed or a verdict changed: the baseline needs a look. Moved rows only: re-key the positions. The full report is in the release assets (`truth-diff-<prev>-<tag>.md` and `.json`, with a checksums file and an attestation); for an older release, run `harness truth-diff` yourself.

**Release assets.** Each release has the full report as assets, `truth-diff-<prev>-<tag>.md` and `.json` (and `_checksums.txt`); the release body has only the summary. A release made before the assets existed has none: run `truth-diff` for the two tags (it needs Go and git, no network). The assets can be checked:

```
gh release verify v0.6.0 --repo yagihash/rivus-bench                 # the release attestation (immutable releases)
gh release verify-asset v0.6.0 truth-diff-v0.5.1-v0.6.0.json --repo yagihash/rivus-bench
gh attestation verify truth-diff-v0.5.1-v0.6.0.json --repo yagihash/rivus-bench \
  --signer-workflow yagihash/rivus-bench/.github/workflows/tagpr.yml   # the build provenance
```

**A ratchet baseline.** `moved` is the same row, so the baseline only re-keys positions and no row is lost; `added` rows are new to it; `removed` (not `ambiguous`) appears only for a key listed in `release/key-changes.json`; for calls and cfg rows whose count changed in a shape, the report lists the old rows as `removed` and the new as `added`, all `ambiguous`, and only the surplus of removed over added is a lost row (what `-check-keys` checks); a `verdict` change is corrected truth, and a score on that row may change with it. If rows were only added, extend the baseline. Combo and return-direction rows come one language at a time, each with its own minor tag: widen a baseline one language at a time (the `combo` string, with its `:ret`, is the key).

**Release checks.** CI fails a release PR that raises the major version, one that is a patch while the truth changed since the latest tag, and one that is a minor while the truth did not change.

**Rust input hash.** `truth/rust/<id>.inputs` is a hash of what decides that fixture's truth, so a pull request re-takes only the fixtures whose hash moved: the fixture's files, its row and meaning table, the shared inputs (the runtime, the toolchain, the build and run code), the resolver, the value-flow code (for a fixture with flow), and the std entries whose name the fixture calls. A truth file that changes without its hash changing fails CI, and every pull request also takes 24 fixtures that it would have kept (`take-truth -audit-inputs 24`, picked from the head of the pull request) and fails, naming the fixture, when their truth differs from the committed one. The files are not part of the truth: they are not compared by `truth-diff`.

**Toolchain.** The committed truth is taken with CI's toolchain (`go.mod`, the `sdk:` pin in `ci.yml`, `rust-toolchain.toml`). `take-truth` and `check-scale` warn on stderr when the local Go, Dart or Rust differs from `_meta.json`; CI's take is authoritative.

## 7. The coverage table and `n/a`

Each row's state is `template` (a fixture and truth exist), `nondeterministic` (a template whose run-scope order the language does not decide; counted apart), `todo`, or `n/a`.

- **An `n/a` always has a reason, and only a reason the language causes** (the syntax cannot be written in a program that runs, or has no meaning there). A structural row (a syntax that only exists inside another row's) says `n/a: structural: <reason>` and names the rows that contain it. "Hard" is not a reason.
- **A cell the harness cannot take** (a limit of the harness: a probe step, a resolver pattern, a build step) is `todo` with its reason, never `n/a`.
- **The G28 axes** (`depth`, `combo`, `lookup`, `alias`) have their own `n/a` reasons, listed in §11.
- **The codegen cells** (§12) have no `n/a`: a mechanism that a language lacks has no cell at all, for the reasons in §12.
- Syntax that exists only behind a language experiment flag (Dart) has the reason `experimental <flag>: <reason>`; it becomes a template when the experiment is part of the language.
- **Other module (`xmod`, `xwork`, §8).** A fixture whose `pkg` cell is `n/a` or `todo` has the same state and reason in `xmod` (`xmod` does not widen the representatives). Rust has `xmod` only for the `E` and `C` representatives: the `I` representatives' `xmod` cells are `todo` with the reason "G17 covers E and C reps only for Rust (the user, 2026-12-09)". An `xmod`/`xwork` cell that is `todo` is not a failure of `check-grammar --no-todo`.
- **Async contexts (§8).** A fixture whose `pkg` cell is `n/a` or `todo` has the same state and reason in every async context: an `n/a` of the argument `pkg` cell is the `n/a` of the context's argument and `:ret` cells alike, while a `todo` follows the `pkg` cell of its own direction (a `:ret` cell is `todo` only from the return `pkg` cell) (the representatives are those of `reps.json`, nothing new). An async context of another language is `n/a` with the reason of the language: Dart has no goroutine, channel, `WaitGroup`, OS thread, mpsc channel or scoped thread (its concurrency is isolates, excluded); Go has no async/await, `Future`, `Stream` or `await for`; Rust async needs a third-party runtime (tokio, excluded), so it has no `await`, `Future`, `Stream` or `await for`. Further `n/a` only for a cause of the language (a goroutine panic ends the process; a `!Send` or `!Sync` capture for `thread`, `mpsc` and `scope`; a base fixture that is nondeterministic itself is `n/a: nondeterministic base`). A limit of the harness is `todo` with its reason. An async cell that is `todo` is a failure of `check-grammar --no-todo`, like any other combo cell.
- A program that another language has and this one has no template for is `not_built: <reason>` in the programs matrix, not `todo`.

### Shapes the language forces

A template may keep a shape that looks unlike the others when the language needs it. These are not bends of the harness (the shape stays if the harness changes), and none of them changes a verdict.

| Shape | Language, set | Why the language forces it | Rows it affects |
|---|---|---|---|
| Typed bindings `let ctx_b: CtxFn<k> = ...`, `let ctx_f: &Box<dyn Fn(..)>` | Rust, `combos/dyn`, `any-downcast` (`any-downcast.tmpl`, `.ret.tmpl`) | `Any::downcast_ref::<T>` needs the type `T` named, so the closure's type is spelled out | the `any-downcast` rows of every context |
| `let [ctx_src] = ctx_e;` (a pattern) instead of `ctx_e[0]` for a `String` | Rust, `combos/elem` (`rustElemLet` in `harness/combos/rustgen.go`) | a `String` cannot move out of an index (E0508) | the String variants of `elem`; the loop rows whose String variant would be moved twice (E0382) are `n/a` in `templates/rust/combos/na-string.json`, with that reason |
| `NopOut` (Dart) and the default methods of `trait Out` (Rust) with an empty body | `programs/*/docsearch` | an empty-body method is what real code writes for a sink that keeps nothing | none (a program's own scaffolding; no row names it) |
| The measured edge mix of `docsearch`: `elem-*` 3-5 %, `dispatch` plus `closure-call` about 25 % | `programs/*/docsearch` | a property of the program: its sinks and analyzers sit behind interfaces, and its postings are structs and maps | none |

## 8. Combos, return direction and programs

**Combos** (`combos/<lang>/`) are one base row's value flow written **inside a context**. The body is inside the context; the source becomes the parameter (or the loaded value) and the sink stays in the body. For each base row with flow truth, `combos/<lang>/reps.json` records the representatives `{"<fixture>": {"E": "<flow id>", "I": "<flow id>", "C": "ctrl-1"}}`: `E` the first explicit `int` flow, `I` the first implicit one, `C` the control. A recorded entry is never recomputed, so a flow added to a base row later changes no combination or key. Flow rows are `<flow id>--<ctx>`.

| ctx | the body runs in | hops, in order |
|---|---|---|
| `call`, `file`, `pkg` | a function; a function in a second file of the package; a function in an imported package or library | `arg-param` |
| `generic` | a generic function (the body binds back to the concrete type) | `arg-param`, `generic-bind` |
| `iface` | a method called through an interface or trait object | `arg-param`, `dispatch` |
| `bound`, `impl-arg`, `impl-ret` | Rust only (G23, static dispatch): the body is a trait method that a generic function with a bound (`fn f<T: Trait>(x: &T)`), a function taking `&impl Trait`, or a function returning `impl Trait` (`make().run(src)`) calls. The compiler resolves the call, so the edge is `static-dispatch`, not `dispatch`; the call is explicit, with no `via` | `arg-param`, `static-dispatch` |
| `bound-dyn` | Rust only (G23): the control of the three above, the same call through `&dyn Trait`, which is a dynamic `dispatch` | `arg-param`, `dispatch` |
| `mixin` | Dart only (G23): the body is a method of a `mixin` that a class applies with `with` (`class C with M {}`), called on an instance (`C().m(src)`). The call is explicit, with no `via` | `arg-param` |
| `closure` | a closure called at once | `capture`, `closure-call` |
| `field` | the value is stored in a field and read back | `field-store`, `field-load` |
| `elem` | the value is stored in a one-element array/list and read back | `elem-store`, `elem-load` |
| `ref` | the value is written through a reference or pointer argument and read back | `arg-param`, `ref-store`, `ref-load` |

`static-dispatch` is not a call edge: its site is the call of the trait method, and its callee is not listed in the hop (the `arg-param` hop of `bound`, `impl-arg` and `bound-dyn` names the function that is called, that of `impl-ret` the method). Go and Dart have no cell for the Rust-only contexts of the table (neither `n/a` nor `todo`). The variants of these contexts, and those of `mixin`, come after the variants of every other context in a fixture, in the argument and in the return direction (`arg-param`, `static-dispatch`, `return-result`; `arg-param`, `return-result` for `mixin`). `mixin` is `n/a` in Go and Rust, whose cells say `the language has no mixin`. Dart `ref` is `n/a`: Dart has no pointer or reference argument, so a callee cannot write into a caller's variable. A flow row of a combo has the base fields and `ctx`, `combo` (`<lang>-<fixture>@<ctx>`, the coverage id of the cell) and `hops`: `[{"edge","site","callee"}]` in the order the value takes them (`callee` only on a call edge). Calls rows have `ctx` and `combo` too; they are taken from the flow runs, so they include the context's edges and the implicit calls of the body. There is no cfg truth for combos.

**Return direction** (`combos/<lang>/return/`): the source is in the caller, the syntax is in the callee body, the body returns the value and the sink is in the caller. Rows have `"dir":"ret"`, the `combo` id ends in `:ret` (`go-ifstmt--if@closure:ret`), the flow id is `<flow id>--<ctx>--ret`, and the hops end with `return-result` (a call edge), or are the store and load of `field`, `elem` and `ref`. A missing `dir` means the argument direction. `grep '@closure:ret"'` finds the return direction only, `grep '"combo":"go-ifstmt--if@closure"'` the argument direction only. A fixture whose value reaches the sink only through an implicit callee with a fixed signature (Rust `fmt`, `drop`) is `n/a` in every context of the return direction.

**Other module** (`combos/<lang>/xmod/`, contexts `xmod` and `xwork`): the callee is in **another module with its own manifest**, not in a package of the same module (`pkg`). The tree is laid out like `return/` (`fixtures/`, `truth/`, `_meta.json`, which adds `"modules": 2` and the join form), and taken with `take-truth -set combos-xmod`. It is the argument direction only (no `ret` rows), with one hop, `arg-param`, and the fields of a `pkg` row. The fixtures are the representatives of `reps.json` and `reps-string.json`.

| join form | language | the two modules |
|---|---|---|
| `replace` | Go (`xmod`) | `app/go.mod` requires `lib` and the root module (the `rt` runtime) with `replace` to relative paths; no `go.sum`; the callee is an exported function of a package of `lib` |
| `work` | Go (`xwork`, E representatives only) | a committed `go.work` joins `./app`, `./lib` and the repository root module (the `rt` runtime), with no `replace` |
| `path-dep` | Dart | `app/pubspec.yaml` has `dependencies: xmod_lib: {path: ../lib}`; the callee is imported as `package:xmod_lib/...` |
| `workspace` | Rust (E and C representatives only) | a workspace with `members = ["app", "lib"]`, `[workspace.dependencies]` for `lib` and the runtime, and `workspace = true` in the members |

The flow id is `<flow id>--xmod` (`--xwork`), the `combo` and coverage id `<lang>-<fixture>@xmod` (`@xwork`), and `ctx` is `"xmod"` or `"xwork"`. A `callee` and a `site` (and a `source` and a `sink`) are paths relative to the fixture's directory, so they begin with `app/` or `lib/`. That directory is `fixtures/<id>/` for an `xmod` row and the sibling `fixtures/<id>@xwork/` for an `xwork` row (the same `fixture` field, `<id>`): `app/fixture.go:16:2` of `array-copy--xwork` is in `<id>@xwork/`, not in `<id>/`. Calls rows come from the same runs; there is no cfg truth.

**Async** (`combos/<lang>/async/`): the construct's body runs **inside an async or concurrent callee**. Only deterministic forms are allowed: one writer and one reader, and the reader blocks on the writer's completion (join, await, recv, `Wait`, scope exit). Racing concurrency, `select` with several ready cases, several writers to one variable, mutex-only protection, timers and sleeps, third-party runtimes (tokio) and Dart isolates are not used. The tree is laid out like `xmod/` (`fixtures/`, `truth/`, `_meta.json`, which lists the contexts of the language), taken with `take-truth -set combos-async`, and holds both directions: the argument direction first (the source is the callee's parameter, the sink is in the body), then the return direction (the body returns, and the caller receives the value by await, join, recv or after `Wait` and sinks it). Return rows have `"dir":"ret"` and a `combo` that ends in `:ret`; the flow ids are `<flow id>--<ctx>` and `<flow id>--<ctx>--ret`, the coverage cells `<lang>-<fixture>@<ctx>` and `<lang>-<fixture>@<ctx>:ret`. Rows have no field that the other combos do not. Each template calls the sink exactly once, from the reader, after it has synchronized; the take runs each fixture's variants three times per source value and fails when the sink sequence differs, and CI takes the tree twice and compares it with the commit.

| ctx | language | the body runs in |
|---|---|---|
| `await` | Dart | an awaited async function |
| `then` | Dart | the callback of a `Future.then`, which the caller awaits |
| `listen` | Dart | the listener of a single-subscription stream made from a finite list, completed by `await sub.asFuture()` |
| `listen-async` | Dart | the listener of a default `StreamController` (not `sync: true`), which the SDK runs from a microtask, completed by `await sub.asFuture()` |
| `awaitfor` | Dart | the body of an `await for` over such a stream |
| `go` | Go | a goroutine started by `go f(src)` (the parameter is the argument); in the return direction the result comes back on a one-shot channel |
| `chan` | Go | the body between an unbuffered `chan T` send and receive; the caller blocks on `<-ch` |
| `wg` | Go | a goroutine that writes a shared variable, which the caller reads after `sync.WaitGroup.Wait()` |
| `thread` | Rust | `thread::spawn(move \|\| ...)`, then `join` |
| `mpsc` | Rust | one sender thread and a blocking `recv` of `std::sync::mpsc::channel` |
| `scope` | Rust | `thread::scope`, borrowing from the caller's frame (the `s.spawn` body) |

The new hop edges are `return-result` (the value comes back to the caller by await, join or the read after `Wait`; a call edge), `then-callback` (the value enters the callback of `.then`), `stream-add` (the value is added to the stream or the finite list the stream is made from), `stream-event` (the stream delivers it to the listener or the `await for` body), `chan-send` and `chan-recv` (the two ends of a channel; Rust's `mpsc` ones too). The hops of a row are the ones its truth records, in the order the value takes them. A context of another language is `n/a` with the reason of §7.

**Dart's contexts.** `await`, `then` and `awaitfor` put the value in the fixture function's local and `listen` in a single-subscription `StreamController` (`sync: true`); the callee of `await`, `then` and `listen` is a function with the parameter, and `awaitfor` runs the body in the loop, the loop variable being the parameter. The SDK calls the callback of `then` and the listener of `listen`, and the calls row says so: `then` is an implicit `await-std` call (`via: "std"`, `via_entry: "Future.then"`) at the `await` where the caller is suspended; `listen` is a `std-callback` of the closure (`via_entry: "StreamController.add"`) at the `add` that delivers the value. The row's `implicit_calls` do not list these two kinds: the context declares them for the callee of its `then-callback` or `stream-event` hop, and any other implicit call must still be claimed by the row's own kinds. A declared callback that the run shows with no site in the fixture fails the take. The listener is a closure that keeps the Future of the async callee it calls, and the caller awaits it after `await sub.asFuture()`, so the reader waits for the body (the hops are `stream-add`, `stream-event` at the closure, `arg-param` to the callee). `listen-async` is `listen` with `StreamController<T>()`: the SDK delivers the event from a microtask, whose stack has no frame of the fixture (the awaiter chain of the suspended `await sub.asFuture()` is not part of the stack the run sees), so the site of the listener's `std-callback` (`via_entry: "StreamController.add"`) is the `add` that the `stream-add` hop names, and the row says `derived: "site"` (§3). The hops are those of `listen`. A context with no return template has no `:ret` cells yet (`not_built` of the coverage, as in the return direction). **Dart's return direction** (rows `--ret`, `dir: "ret"`, ints only, the fixtures in `<fixture>--ret/` next to `<fixture>/` of the async tree): the callee of `await`, `then` and `listen` returns the body's result as a `Future<int>`; the caller sinks it once after it is synchronized. `await` sinks the awaited result (hops `arg-param`, `return-result`); `then` sinks the value of the `then` chain (hops `then-callback`, `return-result`; `return-result` is at the `await`, where the SDK's call of the callback is seen); `listen` adds the awaited result to the stream, the listener stores it, and the caller sinks it after `await sub.asFuture()` (hops `arg-param`, `return-result`, `stream-add`, `stream-event`); `awaitfor` runs the body in the loop, stores the result there and sinks it after the loop (hops `stream-add`, `stream-event`).

**Go's contexts** (argument direction; `go`, `chan`, `wg`; the fixtures are one package, `<fixture>/` of the async tree). The callee is started by a `go` statement and the caller blocks until it completes: `go` passes the value as the argument of `go f(src)` and waits on a one-shot `chan struct{}` that the callee closes after the body; `wg` is the same with `sync.WaitGroup` (`Add(1)`, `Done` after the body, `Wait`); `chan` sends the value on an unbuffered `chan T` (`chan-send`), the callee receives it into the parameter (`chan-recv`, which names the callee) and the caller waits on the same kind of completion chan. The body (and its one sink call) runs in the goroutine, after the receive and before the completion, so the order is fixed. The `go` statement is an implicit call of the kind `go`, which the base rows do not list: the context declares it for the callee of its `arg-param` (`go`, `wg`) or `chan-recv` (`chan`) hop, at the statement's own position (the hop of `go` and `wg` is at the `go` keyword), and any other implicit call must still be claimed by the row's own kinds. There is no `defer` in a template (a deferred call would be one more implicit call); the completion is the last statement of the callee. **Go's return direction** (rows `--ret`, `dir: "ret"`, ints only, the fixtures in `<fixture>--ret/` next to `<fixture>/` of the async tree): the goroutine's function returns the body's result by a channel or a shared variable, and the caller sinks it once, after it has synchronized. `go` sends it on a one-shot buffered `chan T` that the caller receives from (hops `arg-param`, `return-result`, both at the `go` keyword, the call site of the goroutine); `wg` writes it through a pointer to a variable of the caller, which the caller reads after `WaitGroup.Wait()` (hops as `go`); `chan` sends it on an unbuffered `chan T` (`chan-send` in the goroutine's function) and the caller blocks on `<-ch` (`chan-recv`; hops `arg-param`, `chan-send`, `chan-recv`).

**Rust's contexts** (argument direction; `thread`, `mpsc`, `scope`; the fixtures are one crate, `<fixture>/` of the async tree). The body, with its one sink call, runs in the callee that gets the value as its parameter; the caller blocks until it has finished. `thread` calls the callee in the closure of `thread::spawn(move || ..)` and joins; `mpsc` sends the value from the one sender thread (`chan-send`), receives it with a blocking `recv` in the caller (`chan-recv`), joins the sender, and then calls the callee on the caller's thread; `scope` calls the callee in `s.spawn(|| ..)` inside `thread::scope(|s| ..)`, and the closures borrow the value from the caller's frame. Each closure that std runs is named by a `capture` hop (`scope` has two: the closure of `scope` and the one of `s.spawn`), and the context declares the spawn that runs it as an implicit call (`thread-spawn` for `thread::spawn`, `thread-scope` for `thread::scope` and `s.spawn`, the `via_entry` of the wrapper); any other implicit call must still be claimed by the row's own kinds. The run is the one of the thread traps (one live thread at a time): the child answers `d()` from the spawner's decision sequence, from the cursor at the spawn, records its sinks in its own log, and `join` hands both back in the order of the code. No fixture of the base set needs an extra `n/a` for a `!Send` or `!Sync` capture: the closures capture only the source value, and everything else the body makes is made in the thread that runs it. **Rust's return direction** (rows `--ret`, `dir: "ret"`, ints only, the crates in `<fixture>--ret/` next to `<fixture>/` of the async tree; the fixtures of `ret/na.json` have none): the callee returns the body's result and the caller sinks it once, after it has synchronized. `thread` returns it from the closure of `thread::spawn(move || ..)` and the caller takes it from `join()` (hops `capture`, `arg-param`, `return-result`, the last two at the callee's call in the closure); `scope` returns it from the closure of `s.spawn(|| ..)`, whose `join()` result is the value of `thread::scope` (hops `capture` twice, `arg-param`, `return-result`); `mpsc` sends it from the sender thread (`chan-send`) and the caller sinks what the blocking `recv` returns (`chan-recv`; hops `capture`, `arg-param`, `chan-send`, `chan-recv`).

**Dyn** (`combos/<lang>/dyn/`, G22): the callee is reached by a **dynamic call**: the call names no function, the runtime looks the callee up from a value. The tree is laid out like the async one (`fixtures/`, `truth/`, `_meta.json` with the language's contexts, taken with `take-truth -set combos-dyn`, both directions: the return rows have `"dir":"ret"` and a `combo` ending in `:ret`, ints only, the fixtures in `<fixture>--ret/`), is taken twice by CI and compared, and each variant runs 3 times per source value. Only the representatives of `reps.json` are used, and a fixture whose `pkg` cell is `n/a` or `todo` has the same state in every dyn context. A dyn context of another language is `n/a` with the reason of the language. Hops reuse `arg-param` and `return-result`.

**Go's contexts** (`reflect-call`, `reflect-method`, `reflect-index`; one package per fixture): the callee is called by `reflect.Value.Call`: `reflect-call` on `reflect.ValueOf(f)` of the function, `reflect-method` on `MethodByName("M")` of a struct value, `reflect-index` on `Method(0)` of the same (the type has exactly one exported method). The call is an **implicit** one of the kind `std-callback`, `via: "std"`, `via_entry: "reflect.Value.Call"`, at the `Call` expression; the base rows do not list it, and the context declares it for the callee of its `arg-param` hop (any other implicit call must still be claimed by the row's own kinds). The `reflect.Value` is a local that is only assigned from `reflect.ValueOf`, `.MethodByName` or `.Method`; any other call of a method on a std value still fails the take. Each call is on a line of its own.

**Dart's contexts** (`dynamic-call`, `dynamic-fn`, `fn-apply`; the fixtures are `<fixture>/` and `<fixture>--ret/` of the dyn tree): the callee is an `async` function that the caller awaits, reached through a value of the static type `dynamic`. `dynamic-call` calls the method `m` of an object held in a `dynamic` local (`ctxD.m(src)`; a class with that one method), `dynamic-fn` calls a function held in a `dynamic` local (`ctxF(src)`). The call is **explicit**, with no `via`: the VM runs the callee with no trampoline frame (no `noSuchMethod`), and the take fails if a frame between the fixture and the callee ever shows. The hop is `arg-param` at the call (the method name for `dynamic-call`, the `(` of the call for `dynamic-fn`, as for `closure-call`). The return direction (ints only) awaits the result into an `int` and sinks it (hops `arg-param`, `return-result`). `fn-apply` calls `Function.apply(f, [src])` on the same kind of callee: the call is an **implicit** `std-callback`, `via: "std"`, `via_entry: "Function.apply"`, at `apply`; the base rows do not list it, and the context declares it for the callee of its `arg-param` hop (any other implicit call must still be claimed by the row's own kinds).

**Rust's contexts** (`any-downcast`, `any-method`; the crates are `<fixture>/` and `<fixture>--ret/` of the dyn tree): the callee is a boxed closure (`Box<dyn Fn(T)>`; the return direction, ints only, `Box<dyn Fn(T) -> T>`) that the caller first boxes as `Box<dyn Any>`, then recovers with `downcast_ref::<Box<dyn Fn(T)>>()` and calls. The call is **explicit**, with no `via`, like any call of a closure through a variable (`std::any` only tests and recovers a type: nothing of std runs the closure). The hop is `arg-param` at the call of the recovered closure (the start of its variable); the return direction adds `return-result`. The call is on a line of its own. `any-method` boxes a struct value as `Box<dyn Any>`, recovers it with `downcast::<S>()` (the consuming form, which returns a `Result`) and calls its one method `run(&self, ..)`: also an explicit call, with the hop `arg-param` at the method name (the return direction adds `return-result`). A by-name call is `n/a`: Rust has no runtime reflection, so no std API looks up a function or method by name.

**Nest** (`combos/<lang>/nest/`, G23): a context inside another one, as in `call+closure`: the value goes into the outer context, and the inner context's shape is in the outer's body. The tree is laid out like the async one (`fixtures/`, `truth/`, `_meta.json` with the language's pairs, taken with `take-truth -set combos-nest`, both directions in `<fixture>/` and `<fixture>--ret/`, ints only in the return one), is taken twice by CI and compared, and each variant runs 3 times per source value. The contexts are the 23 ordered pairs `<outer>+<inner>` of the sync contexts: every ordered pair of distinct contexts among `call`, `generic`, `iface` and `closure` (12), `field` and `ref` stacked with `closure` and `iface` in both orders (8), and `closure+closure`, `iface+iface` and `generic+generic`. Dart's four pairs of `ref` are `n/a` (Dart has no reference argument). `xmod`, `async` and `dyn` contexts are not nested. A nest fixture is one E representative of `reps.json` (with its control, no I) of each of 10 syntax families, listed in `templates/<lang>/combos/nest/fixtures.json`; a fixture whose `pkg` cell is `n/a` or `todo` has that state in every pair. Ids: the context is `<outer>+<inner>`, the flow `<flow id>--<outer>+<inner>` (`--ret` after it for the return direction), the coverage cell `<lang>-<fixture>@<outer>+<inner>` (`:ret` after it). The generator writes no template of a pair: it renders the inner context's template into the `{BODY}` of the outer's (the base templates for the argument direction, `ret/` for the return one), the inner context reading its source from the outer's parameter and its types and helpers named apart (Go and Dart: `In` after the name; Rust: `_in` after it, and the parameter is `ctx_arg`). No edge is new: the hops of the argument direction are the outer context's, then the inner's; in the return direction the inner's, then the outer's, each in the order of its own return direction. A row declares the implicit calls of its fixture's row, as any combo does; the sync contexts add none.

**Programs** (`programs/<lang>/<name>/`) are synthetic programs with layers stacked and several sources and sinks: `reqhandler`, `cfgreader`, `eventloop`, `pipeline` (all three languages have these four), and `eventbus` (Go, Dart and Rust: an async event flow in which one producer sends events, the subscribers sit in a slice, and the dead-letter file has one writer. Go: a goroutine sends on a channel and a goroutine writes the dead letters. Dart: the producer adds the events to a `StreamController(sync: true)` that an `await for` drains, the dead-letter writer is the listener of a second stream, the last text goes through `await` and `Future.then`; the callback of `then` is an `await-std` call and the listener a `std-callback` one, which the row's `implicit_calls` list. Rust: one producer `thread::spawn` thread sends on an `mpsc` channel and the main thread drains it with a blocking `recv` loop until the sender is dropped and then joins the thread; the dead letters wait in a `Vec` and one `thread::scope` writer thread writes their file, and every sink runs on the main thread), and `plugins` (Go, Dart and Rust: an interface registry (Rust: a `Vec` of (name, boxed closure) entries, and a `Box<dyn Plugin>` that the decorators wrap). `Register` fills a slice of (name, factory) entries, `Open` finds the factory by name, or takes the default one for an unknown name, and the plugin is called through an interface; a decorator logs and passes on, another replaces the text, and `Bind[P Plugin]` (Dart: `Binder<P extends Plugin>.bind`) is the generic-bind edge of a typed registration; the Dart factories are method tear-offs of one class, and the Rust ones closures that capture the shared `Out`. Its sinks are the file, net and db plugins and the decorator's log; the controls are a plugin that was not chosen, a second instance of one plugin type without the configuration, a field that a plugin does not read, and a replaced text), and `router` (Go, Dart and Rust: a middleware chain with a response path. `Chain` wraps a handler in `Recover`, `Log`, `Auth` and `Limit`; the request goes down through `next`, and the response comes back up through the return values, which `Limit` rewrites and `Log` reads for the access line and the metric. A route table is matched by pattern (`/x` exact, `/x/:id` with a path parameter); a per-request bag, read by key and never iterated, carries the user and the token between the layers. `Auth` short-circuits a request whose check fails, and then the body never reaches the handler; a handler that panics (Dart: throws; Rust: returns `Err`, and `Recover` matches it) is answered by `Recover` through a deferred call (Dart: `try`/`on`; the interpolation of the thrown `Failure` is a `tostring` call, and the chain and the route table are called as function values, and so are the top-level checks `allow` and `deny`. Rust: the access line of `Log` is written by the `Drop` of a guard, the middleware are closures that take the next handler and return a boxed one, `chain` wraps them in a `for m in ms.iter().rev()` loop, and the quota is a source, as in Go and Dart, with the scenarios `rt-ok`, `rt-deny` and `rt-limit`). Its sources are a header, a path parameter, the body, a token and the quota; its sinks are the access log (file), the response (network), the metric (database) and the error text; the controls are the short-circuit, a header that the health handler overwrites, the redacted token in the log, a field the response does not read, and a value of another request), and `repo` (Go, Dart and Rust: a generic repository layer. `Repo[K ~string, V]` (Dart: `Repo<K extends Key, V>`, with the key types implementing `Key`; Rust: `Repo<K: Key, V>`, with the store and the codec boxed trait objects) keeps values as text in a `Store` through a `Codec[V]`; `Find` takes a closure predicate, `Update` a closure that rewrites the value, and `Cached[V]` remembers a lookup under a key whose scope is hashed to a constant bucket. A unit of work (`Tx`) tracks the last data written under each key and publishes it in a deferred `Commit` (Dart: in a `finally`; Rust: in the `Drop` of a `Uow` that the caller binds after the world, so it is dropped before the repositories, and the `Drop` is the row's `drop` kind). The predicate, the update and the cache loader are local functions that a builder in the repository's file returns, and the calls of a function value are the `call` implicit kind of the row (Rust: the closures are boxed, and the cache's repository is shared as an `Rc<RefCell<..>>`). Two instantiations (`Repo[UserID, User]`, `Repo[OrderID, Order]`) live in one scenario, and the cache wraps only the order one. Its sources are the entity fields, the lookup key and the tenant; its sinks are the database row, the published change (network), the audit file and the cache key; the controls are an update that overwrites a field before the commit, the cache of the other repository, the hashed scope, a field a sink does not read, and the not-found path), and `docsearch` (Go, Dart and Rust; a holdout program: a check on a program that the fixes were not tuned on, see Holdout below. It is a small full-text search engine with a write phase and a read phase and state between them, so a source enters at ingest and reaches a sink only in a later query or report. The layers, from the bottom up, are `model`, `text` (the analyzers `Stem`, `Lower` and `Fold` behind an interface, which also remember the terms they produced; the tokenizer, a stop list), `index` (two shards with one dictionary each, postings with token positions, a snapshot section for the vocabulary of each analyzer, the document store, `Add`, `Update`, `RemoveFile`, and a deferred `Flush` that writes the snapshot), `rank` (scorers as closures that a maker returns, top-k, the snippet, and the highlighter of the stored fields that a hit carries to the page and the export), `query` (the parser, the planner, term, phrase, any and filter nodes behind an interface, a visitor, and a result cache keyed by the normalised query), `report` (the page, the export file, the metric, the audit line, the error text of a miss, the suggestion list and the slow-query alert) and the entry (the scenarios, the feed that reads documents back from a fake connection, and the fake writes). A call goes down only, apart from the callbacks that a lower layer receives. Documents are analysed into terms and go into the postings of a shard; a second index, the mirror, gets no source. The sources are a document's title, body, tags, author, file name and language hint, and a query's text, filter, page size, sort key, boost, cursor, tenant, user, cache salt and a synonym entry. The sinks are the snapshot sections, the audit file and error text of the index, the query log and the cache key, and the page, export, metric, audit line, error text, suggestion list and slow-query alert of the report, with a second tenant's and the mirror's own. The scenarios are `ds-ingest`, `ds-update`, `ds-delete`, `ds-search`, `ds-repeat`, `ds-report`, `ds-miss`, `ds-suggest` and `ds-slow`; no map is iterated unordered, and no scenario is async. In Go, Dart and Rust it has 100 rows, 50 flows and 50 controls, with the same row keys and reasons in all three (Rust: one `mod` file per layer, the sinks as traits with no-op default methods and an explicit `impl` per fake write, the scorers as `Box<dyn Fn(&Hit) -> i64>` that a maker returns, the query log shared as `Rc<RefCell<dyn Log>>`, the nodes as trait objects, `BTreeMap` for the ordered dictionaries, and the deferred flush as the `Drop` of the index; Dart: one library file per layer, privacy by `_`, the sinks as abstract classes that the fake writes `implement` or extend, the scorers as objects with a `call` method that a maker returns, and the deferred flush as nested `try`/`finally`), and the controls by axis are: call site 7 (`other-call` 3, `other-request` 4), field 7 (`other-field`), element position 6 (`other-element`), receiver type 6 (`other-receiver`), allocation site 6 (`wrong-instance`), overwrite 6 (`overwritten`), constant branch 6 (`dead-branch`) and closure instance 6 (`other-closure`). `reach.json` has `distinct_pairs`, and no control shares the positions of a flow row), and `memfs` (Go and Dart; the second holdout program: an in-memory file system with the layers `model`, `node`, `tree`, `handle`, `snap`, `mount`, `journal` and `report`, and the entry. It has directories whose entries are shared nodes (hard links, open handles), copy-on-write snapshots, a mount table found by prefix, a journal with two implementations behind one interface, and a visitor pipeline that a fold builds from decorators, each of which returns a closure that captures the next. The values that cross the layers are names, texts and attributes. `Meta` has two string dispatches on an attribute name, `Get`/`Set` and `GetGen`/`SetGen`; the generated pair is `model/meta_gen.go`, which `go generate` writes from `gen/gen.go` (the generator is part of the program, and the committed file is what it writes; Dart: one library file per layer, and the generated pair is the extension `MetaGen` in `meta.g.dart`, a `part of 'model.dart'` file that `tool/gen.dart` writes, and the take does not compile `tool/`; the container steps use `first`, `map`, `fold` and `forEach`). The sources are a file's name, second name, text, owner, group and mode, a link's target, a hint, an extended attribute's key and value, a user, a working directory, a new name, flags, an offset, a mount point, a label, a quota and the label of a manifest; the sinks are the listing, export, stat line, close line, usage line, snapshot report, mount line, journal, error text, feed echo, audit, quota, manifest and the scratch copy's export. The scenarios are `fs-create`, `fs-write`, `fs-link`, `fs-rename`, `fs-stat`, `fs-walk`, `fs-snap`, `fs-mount` and `fs-miss`; no scenario is async. It has 100 rows, 50 flows and 50 controls, and the controls by axis are: field 6, overwrite 5, branch 5, alloc 6, ctx 6 (`other-call` 3, `other-request` 3), index 6, recv 5, closure 5, and none 6 (`sanitised` 3, `before-write` 3). 10 controls have `lookup`, 10 `depth` (an object chain of 4 and 5 fields, a mount chain of 6, closure captures of 3, 4 and 5), 6 `combo` and 8 `alias`, each of those three with its `also_reason`, and 8 are `data_dependent`. `reach.json` has `distinct_pairs`, and no control shares the positions of a flow row). A program that a language has no template for is `not_built` in its coverage matrix. Network, file and database I/O are in-process fakes. Each has scenarios (entry functions); in one pass exactly one source takes the pass value and the others a constant. A program may use the async contexts of its language (`go`, `chan`, `wg` for Go; `await`, `then`, `listen`, `awaitfor` for Dart; `thread`, `mpsc`, `scope` for Rust), in the deterministic forms of the combos (one writer per shared slot; no `select`, timer, isolate, tokio or `try_recv`), and then names them in `uses.ctxs`, with the edges `chan-send`, `chan-recv`, `stream-add`, `stream-event`, `then-callback`, `return-result` and `generic-bind` among its `hops`. A program whose `uses.ctxs` has an async context is taken 3 times, and the take fails if the runs differ.

- A flow row has the base fields (`fixture` is the program name, `func` the scenario's entry function) and `id` (`<scenario>--<source id>--<sink id>`), `prog` (`<lang>-prog-<name>`), `source_id`, `sink_id`, `hops` for a reached row (`{"edge","site","callee"}` per layer crossed), `ctxs` (sorted contexts on the path), and `reason` for a control. A reached row whose source and sink are in one function has no hop.
- A control (`flow: false`) has a `reason` from a closed set: `sanitised` (both arms of a branch write the same constant, say), `overwritten`, `other-field`, `wrong-instance`, `before-write`, `dead-branch`, `other-request` (a value of one scenario that another does not read), and four that name the thing a tool must tell apart: `other-call` (one helper called from two sites; the source goes in at one, the sink reads the other), `other-element` (the source is at one position of a list or one key of a map, the sink reads another), `other-receiver` (two types behind one interface; the source went through one, the sink reads the output of the other) and `other-closure` (two closures made by one function; the source is captured by one, the sink calls the other). No reason names a tool's rule.
- A control also has `axis`, derived from its `reason`: `other-field` is `field`, `overwritten` is `overwrite`, `dead-branch` is `branch`, `wrong-instance` is `alloc`, `other-request` and `other-call` are `ctx`, `other-element` is `index`, `other-receiver` is `recv`, `other-closure` is `closure`; `sanitised` and `before-write` have none. A control has `"shared_pair": true` when its `(source, sink)` positions equal those of a flow row (`flow: true`) of the same program: a tool that reports positions only cannot tell the two rows apart. The field is absent otherwise. Both are derived by the take, never written by hand, and are compared fields (a change is a `fields` change in `truth-diff`, not a `verdict` change), not part of the key.
- **`distinct_pairs`.** A program's `reach.json` may have `"distinct_pairs": true` (absent by default). The take then fails when a control of the program has `shared_pair`, naming the control and its source and sink ids: the program promises that no control has the positions of a flow row.
- **Holdout.** A program's `reach.json` may have `"role": "holdout"` (the only value; absent by default), and the take writes `"role": "holdout"` into the program's entry in `_meta.json`. A holdout program is for checking a tool's fixes on a program they were not tuned on: a user who tunes on `programs/` leaves it out. The holdouts are `docsearch` and `memfs`. The mark changes no key and no row.
- Calls rows: `callee`, `fixture`, `implicit`, `prog`, `scenario`, `site`, and `kind`, `stmt`, `via` for an implicit call. There is no cfg truth.
- A control may have `value_dependent: true`, as a `none` row of `stdlib/` may (§10; rows without the mark omit the field): its verdict is decided by the values the take used, not by the code. After the four sources decided the row, the take runs the fixture again with the nine probe strings of §10, and a control whose sink takes more than one value over them is marked. The pass only marks (`flow`, `reason` and `axis` stay as decided), is run twice, and fails the take if the marks differ. Flow rows never have the mark. The same rule holds for the controls of `combos/<lang>/` (every set and both directions) and `programs/<lang>/`; `truth-diff` compares the field as a field change.
- A reach is implicit when only a count or a branch that the value decides tells the values apart; a count loop whose sink also gets the value (`[v]*n(v)`) is explicit, since the elements differ among the values.
- A control may have `data_dependent: true` (rows without the mark omit the field): the control holds because of the data the program holds at run time (a queue without that event, an absent key, a routing table), not because of a constant; a static tool cannot tell it from a flow. Count these apart. The template author declares the mark in `reach.json` (`data_dependent` with a one-line `data_reason`), and the take copies it into the flow truth and fails if the row is not a control (`flow: false`). It does not change `flow`, `reason`, `axis` or the key, and a branch on a literal constant or a fixed option stays unmarked. `truth-diff` compares the field as a field change.
- A control may have `also_axes` (rows without the mark omit the field): the axes the control needs besides its own `axis`, from `lookup`, `depth`, `combo` and `alias`, each once. `depth`, `combo` and `alias` need an `also_reason` (a one-line claim with the path, copied into the truth like `data_reason`), and `also_reason` is not allowed without one of them. For `lookup`: the value is carried only by the element that a scan selects by comparing a key (a slot of a per-request bag, the subscribers of a topic, a route by its name or path, an entry of a config by its key, a frame by its kind). Telling the elements apart needs narrowing by the comparison's condition, which a constant subscript (`index`) does not give. The template author declares it in `reach.json`, and the take copies it into the flow truth, and fails on any other value, on a missing or stray `also_reason`, and on a row that is not a control. All four are a control only, declared by the template author. They do not change `flow`, `reason`, `axis` or the key. `truth-diff` compares the fields as field changes.
- `programs/<lang>/_meta.json` has, per program, `{"pairs": N, "unrelated": M}` (and `"role": "holdout"` for a holdout program): the pairs of scenario, source and sink that the take checked, and those of them that are not listed because the run saw the sink not change. A program has `pairs - unrelated` rows. The truth is the listed reaches and designed controls, not the full matrix.

## 9. Scale generators

A scale generator makes a program of a chosen **shape** and size **N**, with value-flow truth, so a user can measure how a tool's time, memory and recall grow with N. It is `harness/scale`; it does not run your tool.

**Shapes** (all three languages; N is a count of units per lane):

| shape | what grows with N |
|---|---|
| `chain` | call depth: `c0 ... c(N-1)` call each other in a line (two sources, one implicit flow from a branch on a source) |
| `scc` | one strongly connected component of N mutually recursive functions |
| `callsites` | N call sites of one helper (context sensitivity) |
| `nest` | access-path depth: N+1 nested types, one source per level |
| `dispatch` | N implementations of one interface, called through it |
| `closure` | N closures, each capturing its own source, passed to one helper |

Every program has two **lanes**: an int lane (`source`/`sink`) and a string lane (`sourceString`/`sinkString`; Rust `source_string`/`sink_string`), the same structure twice (`-type int|string|both`, default both). Units go into files of `-per-file` units (default 250): `u0000.<ext>`, `u0001.<ext>`, ...

**The packages form.** `-pkgs P` splits `chain` (a line `p0 ... p(P-1)`) and `dispatch` (a star: `api` holds the interface, `p0 ... p(P-1)` the implementations) into P packages (Go packages, Dart library directories, Rust `mod`s), independent of N; P is at most N. `scc` and the other shapes refuse it. In Go the support code is the package `bench` (`bench.Source`, `bench.Sink`, `bench.SourceString`, `bench.SinkString`) and functions are exported (`C0`); file names in the truth have their package directory (`p0/u0000.go`).

**CLI** (run from the repository root; it reads `truth/<lang>/_meta.json` for the toolchain line, `-root` changes where):

```
harness gen-scale -lang go|dart|rust -shape S -n N -out DIR [-type int|string|both] [-per-file 250] [-pkgs 1] [-root .]
harness gen-scale -committed -lang L [-root .]
harness check-scale -lang L [-only globs] [-root .]
harness check-scale -dir DIR
```

`-n` is 3 to 100000 (a Rust `nest` is capped at 2500; `meta.json` has `max_n`). `-out` must be empty or a directory an earlier `gen-scale` wrote and nobody edited (it holds exactly as many files as its `meta.json` counts, else it is refused, not emptied; an edit inside a file is not seen). `gen-scale -committed` also removes a committed program that is no longer listed. `check-scale -only` takes comma-separated globs matched against the whole path (`perf/go/nest/*`); a malformed glob, or one that matches no program, fails. The output is a function of the options and of `truth/<lang>/_meta.json` only. The directory is valid code (Go `go build ./...`; Dart `dart compile kernel`; Rust `cargo build`), meant as input for a static analysis, not for running at a large N. `check-scale -dir <dir>` builds and runs a small one and checks its truth.

**Output.** `bench.<ext>` (support code and entry point), `run.<ext>`, the unit files, the build file (Go `go.mod`, module `scalebench`; Rust `Cargo.toml` and `main.rs`), `flow.jsonl` and `meta.json`.

- `flow.jsonl` is the flow format of §2.3: `fixture` is `<shape>-n<N>`, `id` is `<lane>-<source id>-<sink id>`, `type` is the lane, `source` and `sink` are `file:line:col` of the `source(` and `sink(` token, `implicit` marks the branch flow of `chain`. The positive rows are **complete**: a pair that is not a positive row does not flow (`"complete": true` in `meta.json`). There is one control row per sink, a sample of a non-flow.
- `meta.json` (sorted keys) has `schema`, `lang`, `lang_version`, `toolchain`, `shape`, `n`, `types`, `per_file`, `flow_sources`, `complete`, `counts` (`files`, `lines`, `functions`, `types`, `sources`, `sinks`, `rows`) and, for a capped shape, `max_n`. A split program (`-pkgs P`, P > 1) also has `pkgs` (P) and in `counts` `packages` (the P unit packages, and the api package of dispatch) and `import_edges` (the imports between them: P-1 for chain, P for dispatch). Its rows keep the fixture name of the unsplit program (`chain-n12`); the directory (`n12-p3`) and `pkgs` tell them apart.

**Committed.** `perf/<lang>/<shape>/n3` and `n12` (N = 12, 5 units per file) for every shape, and `perf/<lang>/{chain,dispatch}/n12-p3` (3 packages); a larger N is never committed.

**Measuring.**

1. Sweep N: one program per size and shape (`for n in 250 500 1000 2000 4000; do harness gen-scale -lang go -shape chain -n $n -out $TMPDIR/chain-$n; done`).
2. Sweep P: hold N and sweep `-pkgs` (1, 10, 100, 1000) to see what packages cost; a growth with P (or a fall in recall) is then caused by the packages.
3. Run your tool on the directory as on any project. Sources are calls of `source` and `sourceString` (Rust `source_string`; Go packages form `bench.Source`, `bench.SourceString`), sinks are calls of `sink` and `sinkString` (Rust `sink_string`; Go packages `bench.Sink`, `bench.SinkString`). Measure time and memory with what you use.
4. Score: turn the findings into `(source position, sink position)` pairs as `file:line:col` of the `source(` and `sink(` tokens, as `flow.jsonl` has them. Recall is positive rows found over positive rows; false positives are pairs reported that are not a positive row. Report both per lane (`type`), shape and size. A tool that merges the callee of `callsites`, `dispatch` or `closure` reports N-squared pairs, which are not in the truth. Control rows are samples of non-flows, not a list of them.

## 10. Std functions (`stdlib/`)

```
stdlib/<lang>/_meta.json                   the toolchain of the set
stdlib/<lang>/<kind>/                      the fixture of a kind
stdlib/<lang>/truth/<kind>.flow.jsonl      one row per variant
templates/<lang>/stdlib/<kind>.json        the meaning table of a kind
templates/<lang>/stdlib/na.json            the n/a cells (see below)
templates/<lang>/stdlib/todo.json          the todo cells: functions the harness cannot take yet, with the reason
```

`stdlib/<lang>/<kind>/` has one fixture per kind (`strings`, `format`, `encoding`, `errors`, `collections`; a closed list) with one variant per operand of each std function it covers: the call and nothing else. The tables are `templates/<lang>/stdlib/<kind>.json`; `harness gen-stdlib -lang <l>` writes the fixtures and `check-grammar -lang <l> -set stdlib` checks them. A language with no table for a kind has no fixture for it.

A row's id names the function: `<lang>-stdlib-<func>[@<operand>]` (`go-stdlib-strings.ToUpper`, `go-stdlib-strings.ReplaceAll@old`), and it is stable. `<func>` may be an operator (`dart-stdlib-String.*@s`), so a `*` can appear in an id. The part after `@` names the variant: usually an operand (`@old`), otherwise the shape of the call (`@roundtrip`, `@prefixlen`, `@digits`, `@len`, `@type`), so it is not always a parameter name. A macro row is named without the `!` (`rust-stdlib-format`), because the row-name pattern of the tables has no `!`. A candidate that is not a std function in that language is named after the function of the language it stands for (Dart's `errors--errors.Unwrap` stands for Go's, Rust's `format--runtime-format` for a format taken from a value), and is `n/a` with the reason. A row whose `std_pkg` is a builtin (Go's `len`) names the package of the kind (`strings`). A language operation that the table counts as a row (`map-value-write`, `elem-write`) names the package of what it uses (Rust's `elem-write@refcell` is `std::cell`). One std function is covered in one kind only: a function that two kinds could hold (`strconv.Quote` formats and encodes) is in the kind that its result belongs to (`format`).

A row says its function (`std_func`, `std_pkg`, `std_kind`) and its `carry`, which every row has:

| carry | the sink holds |
|---|---|
| `whole` | the source string (a string sink) |
| `part` | a piece of it |
| `derived` | an int that it decides (a length, an index; a bool is sunk as 0/1) |
| `none` | nothing of it: the result is the same for every source (`flow` is false, `reason: no-dependence`) |

**The `collections` kind** has the functions that hold elements: Go's `slices` and `maps`, and the collection types of Dart and Rust. Its rows are deterministic: a collection holds one element or a fixed list, and a map is read by a fixed key or through sorted keys, never by iteration order. A row that passes a closure to the function names the closure in its operand: `@pass` (the closure only decides), `@mod` (the closure changes the value; in Go it writes a captured variable) and `@const` (the closure ignores the element, the `none` control). The other operands are `@elem`, `@key`, `@val`, `@index` (`List.sort@index`, an index into the collection), `@len` and `@other`. A function that the language's standard library does not have (Go's `map`, `filter` and `fold`) is an `n/a` cell. A lazy adapter is run to its end (`.toList()`), and a closure over a copy changes nothing outside: a row whose value is never observed because of that (a lazy adapter that is never iterated, a write to a copy) is `none` and stays `none` with no mark, since the language causes it.

**Operations and operand forms.** An operand is a lower-case word that may have `-` inside (`@outside-a`, `@range-values-ptr`); a `-other` or `-other-field` operand is the `none` control of its sibling (it reads a field that the source does not reach). A row of the `collections` kind may name a language operation instead of a function: `map-value-write` has one row per shape (a loop over a map's values, an iterator, a copy, a variable), and its body writes the source to a field of the value that a map holds and reads it back by a fixed key. For such a row `std_func` is the name of the operation, not a function, and `std_pkg` is only a package that the fixture imports (`maps`); a shape such as a plain `range` calls no std function. Filter on `std_func` to leave these rows out. `elem-write` is the same for the elements of a slice, a List or a Vec (`<lang>-stdlib-elem-write@<shape>`): the collection holds one object, the body writes the source to its field `f` and the sink reads `coll[0].f`. Its shapes are `range-ptr`, `index` and `slices-values-ptr` in Go; `for-in`, `tolist-for-in`, `foreach`, `map-forced` and `index` in Dart; `iter-mut`, `for-mut-ref`, `iter-mut-for-each`, `index`, `get-mut` and `refcell` in Rust. A write to a copy (Go `range-copy`, Rust `cloned-copy`) and a lazy `map` that is never iterated (Dart `map-lazy`) are `none` with no mark. A shape that the language does not allow is an `n/a` cell of its own, `<kind>--<func>@<operand>` in `na.json` (`go-std-collections--map-value-write@index-assign`), next to the cell of the function. The `encoding` rows `@outside-<field>` decode a document whose bytes hold the source (spliced as JSON-safe text), and `@outside-other` is their `none` control; the bare `@outside` (Dart's `utf8.decode@outside`) decodes bytes that are the source itself. The operand names the shape of the document in the language's own words: Go's `json.Unmarshal@outside-array` and Dart's `jsonDecode@outside-list` are the same shape (a JSON array). An operand is not renamed across languages, since the name follows each language's own type (`array` and `slice` in Go, `list` in Dart); match rows by shape, not by operand. Rust has no JSON decoder in std (`encoding--json` is `n/a`), so its `@outside` rows are `String::from_utf8` and `str::from_utf8` of bytes that hold the source.

An entry of a table may list `implicit_calls`: the implicit-call kinds that its call makes (`std-callback` for a closure that the std function calls, `range-func` for a loop over an iterator). The take allows a listed kind that no run observes, and fails on an implicit call that a run observes and no listed kind of that entry claims.

**The carry rule.** A table's `carry` is a claim; the run decides, and a mismatch fails the take in either direction. The take runs each variant with the four string sources (`src-1`, `src6`, `src-37`, `src1000`) and counts the distinct values the sink received:

| distinct sink values | carry |
|---|---|
| 1 | `none` |
| 2 or 3 | `part` |
| 4 | `whole` for a string sink, `derived` for an int sink (a length, an index, a bool as 0/1) |

Every row has a `carry`, so a user can count the rows with or without `derived`: `whole` + `part` are the rows whose sink holds a piece of the source string, `derived` are the rows that only decide a number. Every kind has at least one row of each carry, and each `derived` row has a `none` control of its kind.

**The implicit rule.** A row's flow is `implicit: true` when the sink value is decided **only by comparing the source**, as in the base set (a comparison operator's result, a conditional's condition, §2.3). That is an equality, order or predicate test, either in the fixture body (a branch or a conditional on a value that comes from the source) or inside the std function: `Compare`, `Equal`, `Contains*`, `Index*`/`indexOf`/`position`/`find`, `HasPrefix`/`startsWith`, `any`/`all`, a count or an index found by a predicate, a sort order or an index decided by comparisons. It stays `implicit: false` when the sink holds or measures the source's data: the source string or a piece of it (`whole` and `part` string sinks), a length or size of the data, a copy, a conversion (`Atoi`, `tryParse`), an encoding or a format. A run cannot tell the two apart, so the table says it (the flow's `implicit`, as in the base set), and a row with `flow: false` is not implicit. A row where either answer could be argued stays `false`.

**Coverage cells.** A language with a `stdlib/<lang>/` tree has one cell per candidate function in `coverage.json` (key `stdlib`, id `<lang>-std-<kind>--<func>`; the operands of a function are one cell). A cell is `template` (with its `carry`), `n/a: <language reason>` (the keys `<kind>--<func>` of `templates/<lang>/stdlib/na.json`) or `todo: <reason>` (the keys `<kind>--<func>` of `todo.json`; ignored once the function has truth). An `n/a` is only for a reason the language causes (`dart:core has no printf-style format function`); a function the harness cannot take is `todo`, never `n/a` (§7). COVERAGE.md and the site count the rows by `carry` for each kind. The `coverage` kind of `truth-diff` compares these cells.

`take-truth -lang <l> -set stdlib [-only <kind>]` takes the set: it runs the variants of each kind with the four string sources (every decision sequence) and writes `stdlib/<lang>/truth/<kind>.flow.jsonl` (one row per variant). The stdlib tree has **flow truth only**: a std callee is named by the flow row's `std_func`, and there are no calls rows, because no probe can observe a call into the standard library (§3). A row has `verbatim`, observed: every string the sink received contains the source string of its pass (false for an int sink). A `none` row has `flow: false` and `reason: no-dependence`. A `none` row may also have `value_dependent: true` (rows without the mark omit the field): its verdict is decided by the values the take used, not by the code (`int.tryParse(s) ?? 0` is always 0 for the four non-numeric source strings, and a numeric source would flow). The four sources all start with `src`, so a test that the sources pass or fail alike (a prefix `src`) would be `none` by accident and the probe strings would not show it; a `none` row chooses the value that the probes can tell (Go's `strings.HasPrefix@s` tests the prefix `1`, which only the probe `12345` has). A static tool cannot tell such a row from a real `none`, so count them apart. The take finds them with a probe pass: after the carry decision it runs the same fixture again with these nine source strings, `12345` (digits), `-7` (a negative number), `true`, `false`, the empty string, `{"a":1}` (a JSON object), `aGVsbG8=` (base64), `68656c6c6f` (hex) and `a%20b` (URL-escaped), the same in every language, and a `none` row whose sink takes more than one value over them is marked. The pass only marks: `flow`, `carry` and `reason` stay as the four sources decided, and the take runs the pass twice and fails if the marks differ. An implicit call that a run observes and no entry lists fails the take. (Go, Dart and Rust.)

**`truth-diff`.** The rows of `stdlib/` are a kind of their own: `std-flow` (keyed by language, kind and row id; `carry` is a verdict field, so a changed carry is a `verdict` change; `std_func`, `std_kind`, `std_pkg`, `verbatim` and `value_dependent` are compared as fields). A tree without `stdlib/` has no such rows. Their reasons follow §6: a function added to an existing kind is `new-variant`; a kind or a language that had no `stdlib/` before is `new-program`; the stdlib coverage cells are compared by the `coverage` kind.

## 11. Axes (`axes/`)

An axis is one thing that a value flow can depend on: the request it belongs to (`ctx`), a field (`field`), an index or a key (`index`), the receiver of a method (`recv`), the allocation site of an object (`alloc`), an overwrite (`overwrite`), a branch (`branch`) or a closure (`closure`). Each axis has a few variants (`local`: all in one function; `call`: through a call; and the ones of its own). The 12 axes of each language's plan have 78 variants (21 in the 8 above, 57 in the 4 G28 axes `depth`, `combo`, `lookup` and `alias`; Go, Dart and Rust alike; the cells that a language cannot write are `n/a`, see below). A tool that follows the flow but does not model the axis reports the control too, so the pairs tell what a tool models.

Each G28 axis is one mechanism per fixture: a fixture passes through exactly one imprecision mechanism unless its variant name says it combines several, so a fix of that mechanism shows in its own rows.

- **`depth`** (31 variants): how long the access path to the value is. The variant is `<shape>-<N>`, `N` being the number of levels; a `*` (pointer or reference dereference) counts as one level.
  - `fld-N`: a field chain `a.b.c`, N = 1 to 5.
  - `elfld-N`: an element then fields, `xs[i].a.b`, N = 1 to 5.
  - `mapfld-N`: a map entry then fields, `m[k].f.g`, N = 1 to 5.
  - `elel-N`: a container of containers with N container levels, N = 2 to 4, mixing slices (lists, vectors) and maps: `xs[0][0]`, `xs[0]["k"][0]`, `m["k"][0]["a"][0]`.
  - `ptr-N`: fields through a pointer or reference, N = 1 to 4 (the fourth is Rust's `Rc<RefCell<..>>`).
  - `cap-N`: a closure that captures a closure, N = 1 to 3.
  - `mix-N`: one long path of fields, pointers and elements, N = 5 to 7, e.g. `s.repo.*db.*rows[*]`.
  - `rd-N`: a shallow write and a deep read path, e.g. `f.files[i].Content.ID[j]`, N = 3 to 5.
- **`combo`** (16 variants): two mechanisms on purpose. `elem-field-key`, `-val`, `-mapkey` and `-mapval` (the key side against the value side of a tuple or a map entry); `elem-field-cap-field` (an element that holds a closure that captures a value with a field); `inst-field` (the same field of two values); `alias-elem-*` (a write through a reference held by an element: `index`, `for`, `pop`, `into-iter`, `iter-mut`, `box`); `alias-key-*` (the same by a map entry: `direct`, `ref`, `values`, `iter`). In Go the `mapkey` and `mapval` variants write `_, _ = k, v` after the range clause: the compiler rejects an unused variable, so the line is there for the language, not to hide a use from a tool.
- **`lookup`** (6 variants): a selection by a key comparison, each through one mechanism: `scan`, `find`, `map`, `miss` (the not-found side), `fifo` (append, then read at `pos++`) and `constkey` (a set and a get with a constant key over `slots[i].v`).
- **`alias`** (4 variants): two names for one storage location, each through one mechanism: a reference to a local `local`, one passed into a call `call`, one kept in a container `held`, a reference to a field `field`.

**Names.** Variant names match `^[a-z][a-z0-9-]*$`, so they may hold digits and hyphens. The fixture is `<axis>--<variant>` (for example `depth--elfld-3`) and its coverage id is `<lang>-axis-<axis>--<variant>`.

**`n/a` of the G28 axes.** Only for a reason of the language, always with the reason in the cell. Go: `depth--ptr-4` (no shared-ownership cell type like Rust's `Rc<RefCell<S>>`; a plain pointer is `ptr-1` to `-3`), `combo--alias-elem-iter-mut` (no by-reference iterator; `range` is `alias-elem-for`), `combo--alias-elem-into-iter` (no consuming iterator; the range loop is `alias-elem-for`), `combo--alias-key-iter` (no by-reference iterator over a map; the range loop is `alias-key-values`) and `combo--alias-elem-box` (no `Box`; a pointer to a pointer is `depth--ptr`). A pointer to a map value does not exist in Go (`&m[k]` is illegal), so the alias x key cells use `map[string]*T`. Dart (8 cells): it has no pointer or reference to a value, and an object variable is already its reference, so `alias--local`, `depth--ptr-1` to `-4` and `combo--alias-elem-box` are `n/a`; it has no consuming or by-reference iterator, so `combo--alias-elem-into-iter` and `-iter-mut` are `n/a`. Dart's other alias cells alias an object (two names for one object, or one object held twice in a container). Rust has no `n/a` cell among them (a map has no `IndexMut`, so the template writes with `get_mut`). A limit of the harness is `todo`, never `n/a`.

**`lookup` and `also_axes`.** The `lookup` axis and the `also_axes: ["lookup"]` mark of §8 are separate measures. The axis fixtures of `axes/` isolate each lookup mechanism in one small program; the mark says that a row of a program (`programs/`) needs lookup besides its own axis. Marking a program control does not add an axes fixture, and an axes fixture does not set the mark.

**Counts.** Per language, the plan has 78 cells: 21 existing plus 31 `depth`, 16 `combo`, 6 `lookup` and 4 `alias`. The fixtures that exist are 78 for Rust, 73 for Go (5 `n/a`) and 69 for Dart (9 `n/a`: the 8 above and the existing `overwrite--ref`).

- **Layout.** `axes/<lang>/fixtures/<axis>--<variant>/` has the program, `axes/<lang>/truth/<axis>--<variant>.{flow,calls}.jsonl` the truth, and `axes/<lang>/_meta.json` the toolchain (as the base truth's), the axes with their variants, and the types. The fixtures are generated from `templates/<lang>/axes/<axis>.json`; `harness gen-axes -lang <l>` writes them and `harness take-truth -lang <l> -set axes [-only <fixture>]` takes the truth.
- **A pair.** A fixture has, for each of the types `int` and `string`, two functions: `flow_<type>` and `ctrl_<type>`. Each has its own `source()` and its own `sink()`; no helper holds either. The control is the flow with exactly one thing changed, so that the sink no longer depends on the source. The take runs both with the four source values (§4): the sink of the flow changes with the source, and the sink of the control is called and does not change, or the take fails.
- **Rows.** Four flow rows for a fixture (two pairs), with the base fields (§2.3) and `axis`, `variant` and `pair` (`<axis>--<variant>--<type>`). The row ids are `<type>--flow` and `<type>--ctrl`. The calls truth is that of the other sets, taken from the runs, with no `implicit` call: every call of an axes fixture is explicit, and the take fails on one that a row does not list.
- **The position-pair rule.** The `(source, sink)` of a control must not equal that of a flow row of the same file, since a tool that reports positions only cannot tell them apart. The take and `check-grammar -set axes` fail on a control that shares its pair; programs mark such a control with `"shared_pair": true` instead (§8).
- **Coverage cells.** A language with an `axes/<lang>` tree has one cell for each variant of the language's plan (§11 above: 78; id `<lang>-axis-<axis>--<variant>`; fields `state`, `reason`, `rows`). A cell is `template` (with its row count), `n/a: <language reason>` (the table says it), or `todo: <reason>` for a variant whose table or truth is not there yet.
- **`truth-diff`.** The rows are the kinds `axis-flow` and `axis-calls`; `source` and `sink` (and the sites and callees of calls) are positions, `flow`, `implicit`, `type` and `sink_type` are the verdict, and `axis`, `variant` and `pair` are compared fields. A tree without `axes/` has no such rows. An added row or cell is `new-variant`.

## 12. Codegen (`codegen/`)

Code that a generator or a macro writes is a place where a value flow goes through text that the author never wrote by hand: `macro_rules!`, a derive, a `go generate` output, a Dart `part` file. The codegen set puts such code between a source and a sink that are written by hand (`let s = source(); <generated thing>; sink(...)`), so a tool must follow the value through the generated code, or through the macro that stands for it. No `source(` or `sink(` appears inside a macro, a generator's input or a generated file. The generators are our own: no `syn`, `quote`, `build_runner`, json_serializable, stringer or mockgen.

- **Layout.** `codegen/<lang>/fixtures/<shape>--<mechanism>/` has the hand-written file, the generated files and the generator's input, all committed; `codegen/<lang>/truth/<id>.{flow,calls}.jsonl` the truth; `codegen/<lang>/_meta.json` the toolchain. The fixtures are rendered from `templates/<lang>/codegen/<shape>.json` (one table for each shape, one variant for each mechanism) by `harness gen-codegen -lang <l>`.
- **Shapes.** `passthru` (the value goes in and comes out), `call` (the generated code calls a hand-written function), `accessor` (a getter), `copy` (our own dup or `copyWith`), `format` (`Display`, `toString`, `String()`), `encode` and `decode`, `dispatch` (a generated `match` or `switch` over constant names), `table` (a generated const table of names with an index) and, for Rust only, `nested` (a macro whose transcriber invokes another macro of ours).
- **Mechanisms.** Go: `generate-func` and `generate-method` (a `<name>_gen.go`), Dart: `part-fn` and `part-mixin` (a `fixture.g.dart` part file), Rust: `macro-rules` (an expression macro), `macro-item` (an item macro), `macro-collapse` (`#[collapse_debuginfo(yes)]`: a call that the transcriber writes is the implicit `macro-expansion` call at the invocation; without it, an explicit call at the transcriber) and `derive` (a derive of the fixture's own `pm/` crate). A mechanism that a language lacks has no cell (see **Mechanisms that have no cell**).
- **Mechanisms that have no cell.** The reason is in the language, and the coverage table does not list the cell as `n/a`.
  - Go has no macro and no derive: the language expands nothing at compile time, and code generation is a separate program (`go generate`) whose output is committed. Dart has no macro and no derive either (the macros experiment was dropped), and its generators (`build_runner`) are separate programs whose output is a `part` file. So `macro-*` and `derive` have no Go or Dart cell.
  - Rust has no generated file that a build step writes into the source tree and a tool reads (`build.rs` output goes under `OUT_DIR` and is brought in by `include!`): its generators are the compiler's own macros, so `generate-*` and `part-*` have no Rust cell.
  - `macro-collapse` (`#[collapse_debuginfo]`) and `nested` (a transcriber that invokes another macro) exist only in Rust, and `macro-collapse` has cells for `call`, `dispatch` and `nested` only, the shapes in which a call written by a transcriber is the subject. `table` is a cell of `macro-item` and `derive` in Rust, and of both mechanisms in Go and Dart.
  - The count of cells for each language is in **Cells**.
- **Go generator.** The Go fixtures are made by `codegen/go/gen/main.go`, which reads the hand-written `fixture.go` with `go/parser` and writes `fixture_gen.go` when `go generate` runs the line `//go:generate go run ../../gen -shape=<shape> -as=<func|method> -type=<T,...>`. The file has the entry probes of every fixture, so CI runs `go generate` and `git diff --exit-code`: what the generator writes is what is committed.
- **Cells.** The plan has 66 cells: Rust 30, Dart 18 and Go 18. Every cell has its table, fixtures and truth, so none is `todo`. The coverage id is `<lang>-codegen-<shape>--<mechanism>`.
- **`gen`.** The place of the generated code, found by searching the variant's `mark` (in `mark_file`, the hand-written file by default). A mark with no slot would match the first type's code for every type, so the table gives `mark_after`, the text of the unit's own declaration that the search starts after; two types with the same `gen` fail the take.
- **Rows.** For each fixture a flow and a control for an `int` and a `string`; the row ids are `<type>--flow` and `<type>--ctrl`. `encode` and `decode` have a pair for each of two constant keys (`alpha`, `beta`), with the ids `<type>--<key>--flow` and `<type>--<key>--ctrl` (8 rows), and the control uses the other key. A row has the base fields (§2.3), `shape`, `mechanism`, `pair` (`<shape>--<mechanism>--<unit>`, the unit being the type, or the type and the key), `key` (keyed shapes only) and `gen`, the position of the generated code: the declaration of the generated function in the generated file (Go, Dart), the invocation `name!(` (Rust `macro_rules!`) or the name of the derive (Rust derive). `gen` is a compared field.
- **The take.** As the axes set (§11): each pair is run with the four source values, the sink of the flow changes with the source and that of the control is called and does not; the `(source, sink)` of a control is not that of a flow row (the position-pair rule, for each key too). The calls truth is that of the other sets, taken from the runs; a call in a generated file has its site in that file. A variant lists the kinds of implicit call that it makes (`implicit_calls`, §3): a listed kind that is not observed is allowed, and an implicit call that no listed kind claims fails the take. A callee that a Rust derive generates has a calls row too: the `pm/` crate writes a probe into the code it emits (`crate::rt::p(..).guard()`), and the callee's id is the position of the derive's name in the hand-written file, which is also the row's `gen` (the generated function has no other place); a call that the generated code makes has its site there, as the implicit `proc-macro-derive` call (§3).
- **Coverage cells.** A language with a `codegen/<lang>` tree has one cell for each mechanism of the language's plan (id `<lang>-codegen-<shape>--<mechanism>`; fields `state`, `reason`, `rows`, with `shape` and `mechanism`). A cell is `template` (with its row count), `n/a: <language reason>` (the table says it), or `todo: <reason>` for a mechanism whose table or truth is not there yet.
- **`truth-diff`.** The rows are the kinds `codegen-flow` and `codegen-calls`; `source`, `sink` and `gen` (and the sites and callees of calls) are positions, `flow`, `implicit`, `type` and `sink_type` are the verdict, and `shape`, `mechanism`, `pair` and `key` are compared fields. A tree without `codegen/` has no such rows. An added row or cell is `new-variant`.
