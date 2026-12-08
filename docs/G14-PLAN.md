# G14 plan: syntax × context, the return direction (the callee runs the syntax and returns the result; the caller passes it to the sink)

Status: a plan, docs only. No template, fixture, truth, harness, CI or DESIGN.md change. The operator shows it to the user; no other G14 task is queued until the user confirms it. Questions for the user are in section 7.

G14 reuses G13 as it is ([G13-PLAN.md](G13-PLAN.md), the user, 2026-12-08): the representative rule and `reps.json`, type `int` only, the nine contexts and their names, the `combos/<lang>/` location, the fields `combo` / `ctx` / `hops`, the context dimension of the coverage table, how truth is taken (run marks, value flow from the meaning tables, the check by running, the calls truth from the flow runs), the G13 `n/a` cells, and one minor release per language. This document says only what differs.

Sources, as read on main at `263b7a38` (2026-12-08): G13-PLAN, DESIGN.md §10 "G13 check", `harness/combos/*.go`, `templates/<lang>/combos/`, `combos/<lang>/reps.json`, `harness/truthdiff`, CI run 47947531456 (`gh run view --json jobs`; step logs are not readable from the sandbox). **Counts** come from a throwaway script (not committed) that reads `reps.json` and `templates/<lang>/meaning/*.json`, fills the body as the generator does and classifies the line of the sink (a static read of the 617 representative bodies, not a run; the generator of G14-CORE recomputes them as its golden).

## 1. What changes

G13: the source is in the caller, the syntax and **the sink are in the callee body**. G14: the source is in the caller, the syntax is in the callee body, the body **returns the value that G13 passed to the sink**, and **the sink is in the caller** (`sink(ctxCall(s))`). Same representatives, same bodies; only the last step moves.

| | G13 | G14 |
|---|---|---|
| caller | `s := source(); ctxCall(s)` | `s := source(); sink(ctxCall(s))` |
| callee | `func ctxCall(src int) { ...; sink(x) }` | `func ctxCall(src int) int { ...; return x }` |
| edges | `arg-param` | `arg-param`, then `return-result` (new) |

The flow row's `source` and `sink` are both in the caller; the body, the `return` and the call are in `hops`. A control is the base control in the same shape: the returned value must not change with the source.

## 2. 0-1: The sink-to-return rewrite

### 2.1 The rule

The generator rewrites the sink line of a representative body, by one rule for the three languages (code in `harness/combos`, task G14-CORE). Every representative body has **exactly one** sink call (the G13 generator already fails on none or two). The sink value is an `int`; `RET` below is its argument.

| form | when | rewrite |
|---|---|---|
| **T** (tail) | the sink call is the last statement of the body, at the top level | the line is removed, `RET` is the result: Go `return RET`, Dart `return RET;`, Rust the final expression `RET` |
| **V** (result variable) | the sink is nested in a block, a branch, a loop or a cfg-attributed block, or statements follow it | a result variable (`ctxRes`, initialised to the language's zero) is declared before the body, the sink call becomes `ctxRes = RET`, and `ctxRes` is the result at the end |
| **X** (nested item) | the sink call is inside a nested `fn` or `impl` item of the body | not rewritable, section 2.3 |

The context template takes `{BODY}` (rewritten) and `{RET}` (the result expression: `RET` or `ctxRes`), so the nine shapes are written once per language and the form is the generator's business.

### 2.2 Cases the task named

- **Multiple sinks.** None: every representative has one sink call (checked on all 166 / 214 / 237 representative bodies of Go / Dart / Rust). A body whose one sink call runs more than once in a run (a loop with several iterations) would lose all but the last value in form V. Today the only sink in a loop is Dart `foreachpartswithpattern` (a one-element list). G14-CORE adds a check to `take-truth`: the base variant of a representative sinks at most once per run; a row that does not is `todo` until the rule is extended. This is a run check, not a static one; the plan measured the static case only.
- **Sinks in branches and loops.** Dart 11 rows (the pattern rows: `if (x case ...) { sink(v); }`, `guardedpattern`, `foreachpartswithpattern`) and Rust 8 (the x86_64 `asm` rows: the sink is inside a `#[cfg(target_arch)]` block) are form V. On a decision path where the base does not reach the sink, the caller now sinks the zero of the result variable. The flow check compares sink values across source values per decision sequence, and that constant does not depend on the source, so a positive is decided by the paths that reach the sink and a control is unchanged.
- **Statements after the sink.** Rust 8 rows keep a trailing `let _ = &c;` (a guard kept alive for drop order) or similar: form V, so that the statement still runs.
- **Async and generator bodies.** Dart 6 rows have an `await` in the body (`awaitexpression`, `blockfunctionbody--async`, `blockfunctionbody--async-star`, `foreachpartswithdeclaration`, `forelement--await-for`, `forstatement--await-for`): the sink is the last statement, so form T; the context function is `Future<int> f(...) async` and the caller `sink(await f(s))` (the variant is already `async` for these rows in G13). The generators themselves (`async*`, `sync*`) are helper declarations that hold no sink. Rust has one row with `block_on(async ...)` in a sync body: form T. Go has no async syntax.
- **Sinks in a nested closure, thread, `go` or `defer`.** None in any language: the meaning tables put the sink as the last statement of the body (Go: 166 of 166 at the top level; `go` and `defer` rows join before the sink). So no closure-assignment rewrite is needed.

### 2.3 The bodies that cannot be rewritten, counted

Representatives of the 608 fixtures that have G13 combos (the G13 `n/a` rows have none and stay `n/a`):

| form | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| T, fixtures | 164 | 201 | 202 | 567 |
| V, fixtures | 0 | 11 | 16 | 27 |
| X, fixtures | 0 | 0 | 14 | 14 |
| G13 `n/a` fixtures (not in the tree) | 2 | 2 | 5 | 9 |

**The 14 Rust X fixtures** are the rows where an implicit trait call reaches the sink: seven `fmt` (`assert`, `assert-eq`, `dbg`, `format`, `panic`, `println`, `write`: `impl Display/Debug for P { fn fmt(..) { rec(self.v) } }` with `fn rec(v) { sink(v) }`) and seven `Drop` (`items-enumerations-enumeration--drop-fields`, `items-implementations-traitimpl--drop`, `items-structs-structstruct--drop-fields`, `items-structs-tuplestruct--drop-fields`, `types-array-arraytype--drop-elements`, `types-never-nevertype--diverge`, `types-tuple-tupletype--drop-elements`). The sink is in a nested `fn` item, which cannot capture a local (E0434), and `fmt` and `drop` have signatures the language fixes (`fmt::Result`, `()`): the value reaches the sink only through the implicit call, so there is no return path for it. The only way out would be a global (`thread_local!`/`static`) written by the item and read by the body, which adds a store and a load that the row's syntax does not have and would make the row measure a global, not a return. The plan therefore makes these 14 rows **`n/a` with that reason (the language fixes the signature of the implicit callee; the value cannot leave through a return)**, **126 cells and 252 flow rows**. If the user wants them, the alternative is in section 7.

No row is `todo` for a harness limit: Go and Dart have no X form, and the V form handles the nested sinks. The classifier is exact for the sink position (it is the same lines the G13 generator already splits on), and a rewrite that nonetheless does not compile or does not pass the check by running fails the take: the row is then reported, not hidden (as G13-PLAN §1.2).

## 3. 0-2: Which contexts have a return direction

**All nine** (Dart eight). Each has a natural callee-side channel for the result, so none is left out:

| ctx | the result leaves by | `hops` (source to sink, in order) | Go sketch of the callee / caller |
|---|---|---|---|
| `call` | `return` | `arg-param`, `return-result` | `func ctxCall(src int) int { BODY; return RET }` / `sink(ctxCall(s))` |
| `generic` | `return` of a generic function | `arg-param`, `generic-bind`, `return-result` | `func ctxGen[T ~int](p T) int { src := int(p); BODY; return RET }` |
| `file`, `pkg` | `return` of a function in another file / package | `arg-param`, `return-result` | the `call` function in `carrier.go` / `carrier/carrier.go`; the carrier no longer needs `sink`, only `rt.D` |
| `closure` | `return` from the closure | `capture`, `closure-call`, `return-result` | `cl := func() int { BODY; return RET }; sink(cl())` |
| `iface` | `return` of the method, called through the interface | `arg-param`, `dispatch`, `return-result` | `type ctxRunner interface{ Run(int) int }`; `sink(r.Run(s))` |
| `field` | the callee stores the result in a field of its receiver; the caller reads it | `arg-param`, `field-store`, `field-load` | `func (b *ctxBox) Run(src int) { BODY; b.f = RET }` / `b.Run(s); sink(b.f)` |
| `elem` | the callee returns a one-element collection; the caller indexes it | `arg-param`, `elem-store`, `elem-load` | `func ctxElem(src int) []int { BODY; return []int{RET} }` / `sink(ctxElem(s)[0])` (Rust: an array `[RET]`, no `vec!`; Dart: `<int>[RET]`) |
| `ref` | the callee writes through an out-parameter | `arg-param`, `ref-store`, `ref-load` | `func ctxOut(src int, out *int) { BODY; *out = RET }` / `var slot int; ctxOut(s, &slot); sink(slot)` (Rust `&mut i32`) |

`field`, `elem` and `ref` get a "store it and return it" shape because that is how values leave a function besides `return`: out-parameters, results kept in a receiver, results in a returned collection. Their store hops are checked by the flow check alone (no call to observe), as in G13-PLAN §3.2; the call into the callee is a calls-truth edge and is checked. Dart `ref` stays `n/a` for G13's reason (Dart has no pointer or reference argument), 214 cells. The edge names are those of G13 except the new `return-result` (the edge G13-PLAN §10 left free for this).

## 4. 0-3: Row id, fields, files, keys

- **Id of a row.** `<lang>-<fixture>@<ctx>:ret`, for example `go-ifstmt--if@closure:ret`. The G13 id (`go-ifstmt--if@closure`) is unchanged and means the argument direction. `:` cannot occur in a fixture id (`[a-z0-9-]`) nor in a context name, so there is no collision with a G13 id, and `grep '@closure'` finds both directions while `grep '@closure"'` finds the argument direction only. The flow id is `<flow id>--<ctx>--ret`. The string is the field `combo` of every G14 flow and calls row, as in G13.
- **A direction field.** Yes: `"dir":"ret"` on every G14 flow and calls row. G13 rows have no `dir`; a missing `dir` means the argument direction, the same default rule as `type` (G12), so no G13 row is edited.
- **Files** (new, G13 files byte-identical). Under the language's tree: `combos/<lang>/return/_meta.json` (toolchain, the same shape as `combos/<lang>/_meta.json`), `combos/<lang>/return/fixtures/<id>/`, `combos/<lang>/return/truth/<id>.flow.jsonl`, `.calls.jsonl`. `reps.json` is **shared, read-only**: the representatives are the G13 ones (same `E`, `I`, `C`), recomputed by nothing. Templates: `templates/<lang>/combos/ret/<ctx>.tmpl` and `templates/<lang>/combos/ret/na.json` (X rows). The command is `gen-combos -dir ret -lang L`; `take-truth -set combos-ret`.
- **truth-diff.** The existing combo kinds read paths of exactly four segments (`combos/<lang>/truth/<file>`, `readFlowAt(.., 4)`); `combos/<lang>/return/truth/<file>` has five, so **G13 kinds do not read it and no G13 row can change**. G14-TD registers `combo-ret-flow` and `combo-ret-calls` (five segments; key `lang`, `fixture`, `id` as `combo-flow`; the calls shape key as `combo-calls`, plus `dir`) and the coverage ids ending `:ret`. Added rows are `added` of these kinds, with the reason `new-program` (as G13-PLAN §4.2), so the report shows them next to, and apart from, `combo-flow`.
- **`-check-keys`.** The latest tag has no `return/` tree, so the check passes for the first G14 release; afterwards a lost key is an error. G14-TD extends the rule "an entry of a base fixture covers its combos" (`harness/truthdiff/keys.go`) to the `combo-ret-*` kinds. Rows of the 14 X fixtures never exist, so no key is lost.

## 5. 0-4: Numbers and time

### 5.1 Rows

| | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| fixtures (one per base row, all contexts in it) | 164 | 212 | 218 | 594 |
| flow rows (the G13 rows, minus Rust X: 252) | 3,177 | 3,872 | 4,167 | **11,216** |
| coverage cells of the return direction | 1,494 | 1,926 | 2,133 | 5,553 |
| template / `n/a` / todo | 1,476 / 18 / 0 | 1,696 / 230 / 0 | 1,962 / 171 / 0 | 5,134 / 419 / 0 |
| calls rows (estimate: the G13 edges plus the same body calls; Rust less its X fixtures) | about 4,400 | about 4,500 | about 7,000 | about 16,000 |

The G13 figures are the committed ones (3,177 / 3,872 / 4,419 flow rows). The calls rows are an estimate (G13 has 16,527; the real count is known when the first task runs). Size on disk is about the size of G13's 7.8 MB; `dir` adds about 10 bytes a row.

### 5.2 CI time

The run times of main (run 47947531456, push to main): whole run **4 min 18 s**; `dart` 3 min 50 s (the longest), `go` 2 min 54 s, `rust` 2 min 7 s, `combos-go` 57 s, `combos-dart` 1 min 22 s, `combos-rust` 2 min 19 s, `changes` 16 s. A job time includes checkout, setup and the harness build; the part that is the take cannot be read (logs), so this treats the whole job as the cost, which is an upper bound. The G14 take has the same fixtures and about the same rows as G13 (Rust −6%), so its cost is taken as the G13 job's: Go 57 s, Dart 1 min 22 s, Rust 2 min 11 s.

| | where | go | dart | rust | whole run |
|---|---|---:|---:|---:|---:|
| **A (recommended)** | the `return` group in the same `combos-<lang>` job, run after the G13 group (`scripts/ci/<lang>.sh combos`; no workflow change) | 1 min 54 s | 2 min 44 s | **4 min 30 s** | about **4 min 46 s** (the Rust combos job decides) |
| B | `combos-ret-<lang>` jobs of their own, in parallel | 57 s | 1 min 22 s | 2 min 11 s | about 4 min 18 s (the `dart` job decides) |

Both are inside the budget of about 6 minutes (G13 ended at 4 min 23 s). A has 1 min 14 s of margin on an upper bound, needs no `.github/workflows/` change and no approval; B costs three runners and the user's approval of the workflow. A is the plan; if a measured `combos-rust` goes over 5 min, the task moves to B (ask then). The take of the three languages is not run twice in one job: A adds a step, not a second take of G13.

## 6. 0-5: Tasks, dependencies, releases

One task is one change of about 200 lines of code (tests, docs and generated files not counted); a language task is a stack of two PRs (the in-file contexts, then the `file` and `pkg` contexts), as in G13. Rules this plan keeps: one task at a time changes the Go files of `harness/truth` and the packages it imports (the Rust shared input hash moves, every Rust truth is retaken); generated files are written per language into disjoint trees (`combos/<lang>/return/`), so the three language stacks do not conflict; `COVERAGE.md` and `coverage.json` are not committed.

```
Wave 0:  G14-CORE        G14-TD        G14-TRUTH
Wave 1:  G14-GO (stack 2)   G14-DART (stack 2)   G14-RUST (stack 2)
Wave 2:  G14-COV         G14-DOC
Wave 3:  G14-CHECK
```

| task | title | depends on | size (code) | label | notes |
|---|---|---|---:|---|---|
| G14-CORE | `feat(combos): the sink-to-return rewrite (forms T, V, X) and the return-direction generator core` | none | ~200 | none | `harness/combos`: the classifier and the rewrite of 2.1 for the three languages, `{BODY}` / `{RET}` in the template loader, `-dir ret`, `templates/<lang>/combos/ret/na.json` for the 14 X fixtures (reasons reviewed like a template), `check-grammar` rows: every representative is T, V or has an `n/a` entry. Tests: the counts of 2.3 as the golden (567 / 27 / 14). No context template yet, so no fixture |
| G14-TD | `feat(truthdiff): combo-ret-flow, combo-ret-calls and :ret coverage ids` | none (the layout of section 4 is fixed here) | ~120 | none | 4: the kinds, `new-program`, five-segment reading, `-check-keys` covering. Tests: an empty `return/` is no change; G13 kinds read nothing under `return/`; a lost key fails and passes with an allow entry |
| G14-TRUTH | `feat(truth): take-truth -set combos-ret, the dir field, the return-result hop` | none | ~150 | none | **changes `harness/truth` (serial)**: the set root `combos/<lang>/return`, `dir`, the `return-result` check (the `(site, callee)` of the call is in the taken calls file), the sink-at-most-once-per-run check (2.2); G13 output byte-identical (a test on a committed G13 fixture). The PR says the effect on the Rust shared hash (one full retake, as G13-TRUTH-*) |
| G14-GO | `feat(combos): Go, the return direction` (2 PRs: `call`, `closure`, `iface`, `field`, `elem`, `generic`, `ref`; then `file`, `pkg`) | CORE, TD, TRUTH | ~200 + generated | **minor** | `templates/go/combos/ret/`; `combos/go/return/` (164 fixtures, 3,177 rows); `scripts/ci/go.sh combos` gains the return group. R1 |
| G14-DART | `feat(combos): Dart, the return direction` (2 PRs: six in-file contexts; then `file` and `pkg`) | CORE, TD, TRUTH | ~200 + generated | **minor** | `Future<int>` and `await` for the 6 async rows; `combos/dart/return/` (212 fixtures, 3,872 rows); `ref` stays `n/a`. R2 |
| G14-RUST | `feat(combos): Rust, the return direction` (2 PRs: seven in-file contexts; then `file` and `pkg`) | CORE, TD, TRUTH | ~200 + generated | **minor** | `combos/rust/return/` (218 fixtures, 4,167 rows); the 14 X fixtures are `n/a`; the 8 `asm` fixtures are taken on CI only (`arch`) as for G13. R3 |
| G14-COV | `feat(coverage): the return-direction matrix` | CORE | ~120 | **minor** (adds cells) | COVERAGE.md section "Contexts, return direction (G14)", `coverage.json` key `combos_ret` (ids `<lang>-<fixture>@<ctx>:ret`); the existing `combos` key and section are not touched. Imports checked with `go list -deps` against `harness/truth` |
| G14-DOC | `docs: the return direction in DESIGN.md and README` | COV, GO, DART, RUST | docs | none | the rule, the tree, the id, the `dir` field |
| G14-CHECK | `docs: G14 check` | all | docs | none | the closing task: "G14 check" in DESIGN.md §10, below |

Three developers fit waves 0 and 1 (three tasks each); wave 2 has two. The task rows are one PR except the three language stacks. **Releases:** one minor per language, as in G13 (R0 tools: CORE, TD, TRUTH, no label, patch or none; R1 Go, R2 Dart, R3 Rust; COV's coverage rows ride in the release of the language whose cells it adds, or in the next one, the operator's call). The stacks are developed in parallel, but **merged one language at a time**, with the release PR merged in between, so each tag holds one language; the order is Go, Dart, Rust. Labels follow the repository rule: `minor` only where `truth-diff` shows rows, never `major`, none for the tool and docs PRs.

**G14-CHECK** (docs only, on main with everything merged, changing nothing to make a condition hold): writes "G14 check" in DESIGN.md §10 with the evidence for conditions 1 to 4: **1** every context of every language has fixtures and truth in the return direction (the matrix of `combos_ret`, no `todo`, every `n/a` with its reason: Dart `ref`, the 14 Rust X fixtures, the inherited G13 cells), and the check by running passes for every row; **2** the truth: `dir`, `combo` and `hops` on every flow row, a `return-result` hop on every call-edge row, calls rows taken by running with no hand-written row, **G14 only adds** (`truth-diff` from the last pre-G14 tag: no change of any old kind, all `combos/<lang>/` files outside `return/` byte-identical); **3** coverage and keys: the return section of COVERAGE.md, `-check-keys` against the first G14 tag, `grep ':ret"'` finds a row's flow and calls; **4** time and releases: the CI job times of main against 5.2, the sizes of the release bodies, the labels (no `major`). It also records the counts of 2.3 recomputed by the generator.

## 7. Questions for the user

1. **The 14 Rust X fixtures (252 rows): `n/a` or a side channel?** Recommended: `n/a`, because the language fixes the signature of the implicit callee (`fmt`, `drop`), so the value cannot leave through a return (2.3). The alternative is a `thread_local!` written by the nested item and read by the body: the 14 rows are then measured, 252 more rows (11,468 in all), but they measure a store and a load of a global, not a return, and need two more hops (`global-store`, `global-load`). Which?
2. **CI: A (the return group in the existing `combos-<lang>` jobs, about 4 min 46 s) or B (jobs of their own, about 4 min 18 s, needs the workflow approval)?** Recommended: A.
3. **Confirm the id `<lang>-<fixture>@<ctx>:ret` with `"dir":"ret"`** (4). The alternative is a prefix form (`@ret.<ctx>`), which makes `grep '@closure'` find only the argument direction.

## 8. What this plan leaves out

- Implementing anything; any change to templates, fixtures, truth, perf, harness, CI or `.github/`.
- Nested contexts, a Dart mixin form of `iface`, Rust static dispatch (`impl Trait`, generics instead of `dyn`), a `kill` control per context: as in G13-PLAN §10.
- String types (G17): `int` only, as in G13.
- A tool adapter or scoring; the `check-scale` hint; `.github/ghmint/`, rulesets and settings.
- Measurements that need the code: the real calls row count, the real take times and whether any rewritten body fails the check by running (G14-CHECK takes them).
