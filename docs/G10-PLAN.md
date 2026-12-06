# G10 plan: string variants, conditions 2 and 3

Status: a plan, docs only. No template, fixture, truth or harness changes. It classifies every row that has value-flow truth for conditions 2 and 3 of G10 (goals.md §3) and proposes how to split the work into tasks.

Sources, as read when this was written:

- DESIGN.md §4 and §4.1 (the meaning tables, the Go rules, `flow_reason`).
- The string-variant design of task 00261, DESIGN.md §4.3, **in PR #333 (open, not merged)**: a string source returns `"src"` plus the decimal of the source value, string sinks are recorded apart from the int sinks, a meaning flow gets an optional `type` (`"int"` by default, or `"string"`), and a slot that the template types differently says so in the entry. The generator, the table checker and the `type` field of the truth rows are condition 1 (task 00259), not written yet.
- `harness coverage` on main at 4a41f0a4: Go 164, Dart 214 and Rust 228 rows have a meaning entry. (The task text said Dart 213; the table has 214.)
- goals.md is not in the repository. Conditions 2 and 3 are read from the task text: condition 2 = a string variant for every row where one has meaning; condition 3 = every other flow row says in its row why it has none.

## 1. The three classes

| class | meaning |
|---|---|
| `string` | The row gets a string variant. **type-agnostic**: the entry's flows carry a string unchanged (assignment, call, return, field, collection, closure, channel, pattern...). **string-specific**: the syntax has a string meaning of its own (`+`, `+=`, interpolation, adjacent strings, `fmt`/`format!`, slicing, `strings.Map`...); the note says what the string body does differently. |
| `int-only` | The syntax has no meaning for strings (arithmetic, bitwise, numeric operators, `++`/`--`, numeric cast, asm registers...). The note is the one-line reason that goes into the row (condition 3). |
| `ask` | Cannot be decided from the table; the note says why. None is left: the 23 that were `ask` were decided by the user (section 4.1) and are `string`. |

How the rows were decided:

- **Selector and condition flows stay int.** A flow whose `via` is `control`, `compare` or `index-select` reads an int that picks a branch, a case or an index (`c >= 0`, `& 1`). The row is still `string`: the value flows are the string ones, and the entry declares the selector slots as int (the design allows a slot to be typed differently). The note lists the flow ids that stay int.
- **Comparison rows are not `int-only` when the language compares strings.** The task text lists comparison as int-only. That is true where the operator is not defined on strings (Dart `<`, `>`, `<=`, `>=`), and those rows say so. Go's six comparison operators, Dart `==`/`!=` and Rust's `==`, `!=`, `<`... are defined on strings, but the result is a bool that the row reads through an **int** sink, so a string source would need an int sink in the same variant, which §4.3 does not have ("a variant uses one kind of sink"). These rows were `ask` and are now `string` with a `sink_type` (section 4.1), because writing "no string meaning" in the row would be untrue.
- **Estimated lines** (`~lines` below) are the size of the meaning-table change for the row. A row whose body has no int type name or int literal in it takes `type: string` on its flows: about one line per flow. A row whose body names `int`/`i64`, starts a result at `0` or uses a `-5` marker, and every string-specific row, needs a string body: body lines plus flows plus 3. The test for "names an int" is a regexp over the body and its declarations, so the numbers are estimates (about plus or minus 25% per row). int-only rows count 2 lines each for the reason text. The 23 rows that were `ask` count 25 lines each (Go, Dart) or 35 (Rust).

## 2. Summary

Counts are rows with value-flow truth. "rewrite" is the number of `string` rows that need their own string body by the estimate above.


### Go: 164 rows: 143 string (11 string-specific, 132 type-agnostic), 21 int-only, 0 ask

| category | rows | string | int-only | ask | rewrite | ~lines |
|---|---:|---:|---:|---:|---:|---:|
| statements | 68 | 62 | 6 | 0 | 55 | 947 |
| expressions | 69 | 55 | 14 | 0 | 49 | 819 |
| declarations | 6 | 6 | 0 | 0 | 5 | 94 |
| types | 8 | 8 | 0 | 0 | 8 | 139 |
| traps | 13 | 12 | 1 | 0 | 12 | 240 |
| **total** | 164 | 143 | 21 | 0 | 129 | 2239 |

### Dart: 214 rows: 181 string (5 string-specific, 176 type-agnostic), 33 int-only, 0 ask

| category | rows | string | int-only | ask | rewrite | ~lines |
|---|---:|---:|---:|---:|---:|---:|
| statements | 43 | 43 | 0 | 0 | 34 | 653 |
| expressions | 102 | 70 | 32 | 0 | 48 | 1082 |
| declarations | 48 | 47 | 1 | 0 | 23 | 344 |
| patterns | 18 | 18 | 0 | 0 | 12 | 151 |
| async | 3 | 3 | 0 | 0 | 3 | 42 |
| **total** | 214 | 181 | 33 | 0 | 120 | 2272 |

### Rust: 228 rows: 195 string (15 string-specific, 180 type-agnostic), 33 int-only, 0 ask

| category | rows | string | int-only | ask | rewrite | ~lines |
|---|---:|---:|---:|---:|---:|---:|
| expressions | 114 | 91 | 23 | 0 | 87 | 1690 |
| statements | 9 | 9 | 0 | 0 | 9 | 151 |
| patterns | 12 | 12 | 0 | 0 | 12 | 181 |
| items | 37 | 35 | 2 | 0 | 35 | 691 |
| types | 14 | 14 | 0 | 0 | 14 | 297 |
| paths | 1 | 1 | 0 | 0 | 1 | 19 |
| attributes | 8 | 8 | 0 | 0 | 8 | 131 |
| macros | 21 | 13 | 8 | 0 | 13 | 210 |
| traps | 12 | 12 | 0 | 0 | 12 | 299 |
| **total** | 228 | 195 | 33 | 0 | 191 | 3669 |

Reading the numbers: most rows (83% of Go, 83% of Dart, 80% of Rust) get a string variant. The `int-only` rows are concentrated in operators: Go 21 (arithmetic and bitwise `BinaryExpr`, numeric `UnaryExpr`, `IncDecStmt`, `range n`, `sort.Search`), Dart 33 (the same operator families and compound assignments, `is` and enum selectors) and Rust 33 (the same, plus asm, unions, `as`, discriminants, lazy booleans, negation). Rust has the most rewrite: its bodies spell `i64` everywhere, so almost every Rust string entry carries its own body unless the Rust string design (task 00262) gives the body a type placeholder (see section 5).

## 3. Proposed task split

**The per-pull-request "N rows" counts include the `ask` rows** (the 23 decided in section 4.1), although the text below says their lines are left out of the line counts. **The per-language headings ("Go: 4 tasks, 11 pull requests, about 2064 lines" and the like) and the totals of G10-RUST-3, G10-RUST-4 and G10-RUST-5 are the numbers from before the decision**; section 2 has the numbers after it (Go 2239, Dart 2272, Rust 3669 lines).

Budget: about 200 lines of meaning-table change per pull request, at most 3 stacked pull requests per task. Packing: rows are taken by category, then by kind (one meaning file per kind, so tasks of different kinds touch different files); a kind is never split between pull requests; a pull request is closed when the next kind would take it past about 230 lines. Small neighbouring categories share a task when together they fit 3 pull requests. A condition 3 reason goes in the same pull request as the kind's string variants, so every kind is finished by one task. The 23 rows that were `ask` are decided (section 4.1) and are assigned below: the Rust ones to the Rust task that owns their kind (their lines are **not** in the PR line counts of that task, which are the numbers before the decision; the owner of the task re-packs, and a pull request may need to be split), the Go and Dart ones to one follow-up task.

**The exception to the packing rule (a kind is finished by one task):** G10-ASK-GODART edits `BinaryExpr`, `slices-indexfunc`, `BinaryExpression` and `AssignmentExpression`, kinds that G10-GO-2, G10-GO-4 and G10-DART-2 had already finished; that is why it runs after them.

**Go and Dart tasks have no order between them**, and none among a language's tasks: they edit different `templates/<lang>/meaning/<Kind>.json` and `templates/<lang>/rows/<Kind>.json` files, and the runtimes are in place after 00261 (#333) and the generator after 00259. Truth files are regenerated by each pull request. **Rust is one chain**: the Rust runtime and the Rust inputs hash are shared by every Rust fixture, so every task starts from the one before it (the first one carries the first re-take of all string-variant fixtures).

### Go: 4 tasks, 11 pull requests, about 2064 lines

**G10-GO-1** (statements; 3 PR, about 570 lines, 38 rows)

- PR 1: ~220 lines, 16 rows: AssignStmt, BlockStmt, BranchStmt, CaseClause
- PR 2: ~127 lines, 8 rows: CommClause, DeclStmt
- PR 3: ~223 lines, 14 rows: DeferStmt, ExprStmt, ForStmt

**G10-GO-2** (statements + expressions; 3 PR, about 534 lines, 57 rows)

- PR 1: ~227 lines, 21 rows: GoStmt, IfStmt, IncDecStmt, RangeStmt
- PR 2: ~150 lines, 9 rows: ReturnStmt, SelectStmt, SendStmt, SwitchStmt, TypeSwitchStmt
- PR 3: ~157 lines, 27 rows: BinaryExpr, CallExpr

**G10-GO-3** (expressions + declarations; 3 PR, about 606 lines, 48 rows)

- PR 1: ~230 lines, 17 rows: CompositeLit, FuncLit, Ident, IndexExpr
- PR 2: ~203 lines, 16 rows: IndexListExpr, KeyValueExpr, SelectorExpr, SliceExpr, StarExpr
- PR 3: ~173 lines, 15 rows: TypeAssertExpr, UnaryExpr, FuncDecl, GenDecl, TypeSpec

**G10-GO-4** (types + traps; 2 PR, about 354 lines, 21 rows)

- PR 1: ~139 lines, 8 rows: ArrayType, FuncType, InterfaceType, StructType
- PR 2: ~215 lines, 13 rows: errors-as, errors-is, errors-unwrap, fmt-error, fmt-format, fmt-gostring, fmt-string, slices-indexfunc, slices-sortfunc, sort-search, sort-slice, sort-sort, strings-map

### Dart: 4 tasks, 12 pull requests, about 2172 lines

**G10-DART-1** (statements; 3 PR, about 653 lines, 43 rows)

- PR 1: ~224 lines, 16 rows: AssertStatement, Block, BreakStatement, CaseClause, CatchClause, CatchClauseParameter, ContinueStatement, DoStatement, ForEachPartsWithDeclaration, ForEachPartsWithIdentifier, ForEachPartsWithPattern, ForPartsWithDeclarations, ForPartsWithExpression
- PR 2: ~224 lines, 16 rows: ForStatement, FunctionDeclarationStatement, IfStatement, LabeledStatement, ReturnStatement, SwitchCase, SwitchDefault, SwitchPatternCase
- PR 3: ~205 lines, 11 rows: SwitchStatement, TryStatement, VariableDeclarationStatement, WhileStatement

**G10-DART-2** (expressions; 3 PR, about 494 lines, 67 rows)

- PR 1: ~187 lines, 22 rows: AdjacentStrings, ArgumentList, AsExpression, AssignmentExpression
- PR 2: ~222 lines, 34 rows: BinaryExpression, CascadeExpression, ConditionalExpression, ConstructorReference, DotShorthandConstructorInvocation, DotShorthandInvocation, DotShorthandPropertyAccess, ExtensionOverride, ForElement, FunctionExpression, FunctionExpressionInvocation
- PR 3: ~85 lines, 11 rows: FunctionReference, IfElement, ImplicitCallReference, IndexExpression, InstanceCreationExpression, IsExpression, ListLiteral, MapLiteralEntry

**G10-DART-3** (expressions + declarations; 3 PR, about 662 lines, 62 rows)

- PR 1: ~227 lines, 7 rows: MethodInvocation, NamedArgument
- PR 2: ~217 lines, 25 rows: NullAwareElement, ParenthesizedExpression, PatternAssignment, PostfixExpression, PrefixExpression, PrefixedIdentifier, PropertyAccess, RecordLiteral, RecordLiteralNamedField, RethrowExpression, SetOrMapLiteral, SpreadElement, StringInterpolation, SuperExpression, SwitchExpression
- PR 3: ~218 lines, 30 rows: ThisExpression, ThrowExpression, BlockClassBody, BlockEnumBody, BlockFunctionBody, ClassDeclaration, ClassTypeAlias, ConstructorDeclaration, ConstructorFieldInitializer, ConstructorName, DeclaredIdentifier, EnumConstantArguments, EnumConstantDeclaration, EnumDeclaration, ExpressionFunctionBody, ExtendsClause, ExtensionDeclaration, ExtensionOnClause, ExtensionTypeDeclaration, FieldDeclaration, FieldFormalParameter

**G10-DART-4** (declarations + patterns + async; 3 PR, about 363 lines, 42 rows)

- PR 1: ~170 lines, 21 rows: FormalParameterDefaultClause, FormalParameterList, FunctionDeclaration, MethodDeclaration, MixinDeclaration, MixinOnClause, PatternVariableDeclaration, PrimaryConstructorBody, PrimaryConstructorDeclaration, PrimaryConstructorName, RedirectingConstructorInvocation, RegularFormalParameter, SuperConstructorInvocation, SuperFormalParameter, TopLevelVariableDeclaration, VariableDeclaration, VariableDeclarationList, WithClause
- PR 2: ~151 lines, 18 rows: AssignedVariablePattern, CastPattern, ConstantPattern, DeclaredVariablePattern, GuardedPattern, ListPattern, LogicalAndPattern, LogicalOrPattern, MapPattern, MapPatternEntry, NullAssertPattern, NullCheckPattern, ObjectPattern, PatternField, RecordPattern, RelationalPattern, RestPatternElement, WhenClause
- PR 3: ~42 lines, 3 rows: AwaitExpression, YieldStatement

### Rust: 7 tasks, 19 pull requests, about 3249 lines

**G10-RUST-1** (expressions; 3 PR, about 447 lines, 29 rows)

- PR 1: ~105 lines, 8 rows: ArrayExpression, IndexExpression, AwaitExpression, AsyncBlockExpression
- PR 2: ~176 lines, 10 rows: BlockExpression, UnsafeBlockExpression, CallExpression
- PR 3: ~166 lines, 11 rows: ClosureExpression, FieldExpression, GroupedExpression

**G10-RUST-2** (expressions; 3 PR, about 492 lines, 25 rows)

- PR 1: ~199 lines, 10 rows: IfExpression, BreakExpression, ContinueExpression
- PR 2: ~157 lines, 8 rows: InfiniteLoopExpression, IteratorLoopExpression, LabelBlockExpression, PredicateLoopExpression
- PR 3: ~136 lines, 7 rows: MatchExpression

**G10-RUST-3** (expressions + statements; also the 6 `ComparisonExpression` ask rows, about 210 lines more, so PR 1 grows to about 420 lines and the task re-packs it; 3 PR, about 585 lines, 63 rows)

- PR 1: ~211 lines, 26 rows: MethodCallExpression, ArithmeticOrLogicalExpression, AssignmentExpression, BorrowExpression, ComparisonExpression
- PR 2: ~222 lines, 26 rows: CompoundAssignmentExpression, DereferenceExpression, LazyBooleanExpression, NegationExpression, TryPropagationExpression, TypeCastExpression, PathExpression, RangeExpr, RangeFromExpr, RangeInclusiveExpr, RangeToExpr, RangeToInclusiveExpr
- PR 3: ~152 lines, 11 rows: ReturnExpression, StructExpression, TupleExpression, TupleIndexingExpression, UnderscoreExpression, ExpressionStatement

**G10-RUST-4** (statements + patterns + items; also the 2 `ExternBlock` and 2 `Function` ask rows (`ExternBlock#safe`, `ExternBlock#unsafe`, `Function#extern`, `Function#unsafe-extern`), about 140 lines more, so PR 2 grows to about 355 lines and the task re-packs it; 3 PR, about 615 lines, 42 rows)

- PR 1: ~222 lines, 13 rows: LetStatement, IdentifierPattern, ReferencePattern, RestPattern
- PR 2: ~216 lines, 20 rows: SlicePattern, StructPattern, TuplePattern, TupleStructPattern, WildcardPattern, Enumeration, ExternBlock, Function, FunctionParamPattern, ShorthandSelf
- PR 3: ~177 lines, 9 rows: TypedSelf, ConstParam, GenericParams, LifetimeWhereClauseItem, TypeParam, InherentImpl

**G10-RUST-5** (items + types + paths; also `TraitImpl#derive-partial-eq` (PR 1, about 35 lines more) and `BareFunctionType#qualified` (PR 2, about 35 lines more); 3 PR, about 470 lines, 28 rows)

- PR 1: ~189 lines, 13 rows: TraitImpl, StaticItem, StructStruct, TupleStruct, Trait, Union
- PR 2: ~159 lines, 10 rows: TraitBound, ArrayType, BareFunctionType, ImplTraitTypeOneBound, NeverType, RawPointerType, ReferenceType, SliceType, TraitObjectType
- PR 3: ~122 lines, 5 rows: TraitObjectTypeOneBound, TupleType, QualifiedPathInExpression

**G10-RUST-6** (attributes + macros + traps; 3 PR, about 559 lines, 37 rows)

- PR 1: ~131 lines, 8 rows: OuterAttribute, CfgAttrAttribute, CfgAttribute, CfgSelect
- PR 2: ~210 lines, 21 rows: DirSpec, DualDirSpec, DualDirSpecExpression, RegOperand, MacroRulesDefinition, MacroInvocation
- PR 3: ~218 lines, 8 rows: assert, assert-eq, dbg, format, mpsc, mutex-arc, panic, println

**G10-RUST-7** (traps; 1 PR, about 81 lines, 4 rows)

- PR 1: ~81 lines, 4 rows: thread-scope, thread-spawn, vec, write

Order of the Rust chain: the numbers above; the first task also waits for the string runtime of 00262.

### Go and Dart ask rows: 1 task, 2 pull requests, about 275 lines

**G10-ASK-GODART** ("Go and Dart ask rows"; runs after G10-GO-2, G10-GO-4 and G10-DART-2, because the kinds are theirs: `BinaryExpr` and `slices-indexfunc`, `BinaryExpression` and `AssignmentExpression`; it needs `sink_type`, which 00264 writes into DESIGN.md §4.3)

- PR 1: ~175 lines, 7 Go rows: `BinaryExpr#bang-eq`, `BinaryExpr#eq-eq`, `BinaryExpr#gt`, `BinaryExpr#gt-eq`, `BinaryExpr#lt`, `BinaryExpr#lt-eq`, `slices-indexfunc`
- PR 2: ~100 lines, 4 Dart rows: `BinaryExpression#bang-eq`, `BinaryExpression#eq-eq`, `BinaryExpression#star`, `AssignmentExpression#star-eq`

## 3.1 Trade-offs recorded after the tasks ran

- **Rust int bodies that go through `.clone()` (#359).** Some Rust int bodies (`UnsafeBlockExpression`, and the tail-temporary and statement-temporary rows) call `.clone()` so that one body serves both the int and the string variant of the row. The int value is `Copy`, so the call changes nothing for it; the alternative is a second body per row, which the plan counted as a rewrite.
- **Int fixture bodies rewritten with unchanged verdicts (#371).** The int fixture bodies of `#binding`, `#guard-let-chain` and `#scrutinee-temporary` were rewritten to carry a string variant too. Their verdicts (which flows are true, which are the control) did not change.

## 4. Rows to ask the user about

23 rows were `ask`, in three decisions. The user decided all three on 2026-12-06 (section 4.1); the text below is the question as it was asked.

**1. Comparisons: a string source with an int sink?** 16 rows. Strings have these operators, but the result is a bool that the row reads through an **int** sink (`r ? 1 : 0`, `sink(i)`), so a string variant would need a string source and an int sink in one variant, and §4.3 says a variant uses one kind of sink.

- Go (7): `BinaryExpr#bang-eq`, `BinaryExpr#eq-eq`, `BinaryExpr#gt`, `BinaryExpr#gt-eq`, `BinaryExpr#lt`, `BinaryExpr#lt-eq`, `slices-indexfunc`.
- Dart (2): `BinaryExpression#bang-eq`, `BinaryExpression#eq-eq`. The Dart `<`, `>`, `<=`, `>=` rows are `int-only`: `String` has no such operator.
- Rust (7): `expressions/operator-expr.ComparisonExpression#bang-eq`, `expressions/operator-expr.ComparisonExpression#eq-eq`, `expressions/operator-expr.ComparisonExpression#gt`, `expressions/operator-expr.ComparisonExpression#gt-eq`, `expressions/operator-expr.ComparisonExpression#lt`, `expressions/operator-expr.ComparisonExpression#lt-eq`, `items/implementations.TraitImpl#derive-partial-eq`.

Recommendation: allow it (a `sink_type` next to `type` on the flow, so a flow can have a string source and an int sink), because the question these rows ask is whether a tool sees that a compared string decides an int result. It is one more field on the meaning side. If the answer is no, the rows become `int-only` with the reason "the result is a bool read through an int sink".

**2. Dart `String * int`.** 2 rows: `AssignmentExpression#star-eq`, `BinaryExpression#star`. `'ab' * 3` repeats a string: the left operand is a string flow, the right one is an int count. Recommendation: `string` for the left operand's flow only; the count stays an int selector.

**3. Rust `extern "C"` with a string.** 5 rows: `items/external-blocks.ExternBlock#safe`, `items/external-blocks.ExternBlock#unsafe`, `items/functions.Function#extern`, `items/functions.Function#unsafe-extern`, `types/function-pointer.BareFunctionType#qualified`. `String` and `&str` are not FFI-safe: `improper_ctypes` and `improper_ctypes_definitions` warn. The syntax under test is the ABI qualifier. Recommendation: `string`, with `#[allow(improper_ctypes_definitions)]` in the fixture's decls; the alternative (a pointer plus a length) changes what the row shows, so the row would be `int-only` with the reason "an `extern "C"` signature takes FFI-safe types; a string is not one".

## 4.1 Decisions

The user decided the three questions of section 4 on 2026-12-06. All 23 rows are now `string`, and none is left `ask`.

1. **Comparisons (Go 7, Dart 2, Rust 7 rows): one variant may have a string source and an int sink.** They are not `int-only`. A flow gets an optional `sink_type`, written only when it differs from `type`; when it is omitted, the sink has the source's type. (DESIGN.md §4.3 gets the field in task 00264; this plan does not change DESIGN.md.)
2. **Dart `String * int` (`BinaryExpression#star`, `AssignmentExpression#star-eq`):** only the left operand's flow is a string; the count stays an int selector.
3. **Rust `extern "C"` (5 rows: `ExternBlock#safe`, `ExternBlock#unsafe`, `Function#extern`, `Function#unsafe-extern`, `BareFunctionType#qualified`): string variants are allowed,** with the lint allowed on that function or block only, never crate-wide: `#[allow(improper_ctypes)]` on an extern block declaration, or `#[allow(improper_ctypes_definitions)]` on an `extern "C" fn` definition or function-pointer type, whichever is needed.

Who does the rows: the Rust rows are in the Rust task that owns the kind (`ComparisonExpression` in G10-RUST-3, `ExternBlock` and `Function` in G10-RUST-4, `TraitImpl#derive-partial-eq` and `BareFunctionType#qualified` in G10-RUST-5); the Go and Dart rows are in the follow-up task "Go and Dart ask rows" (G10-ASK-GODART), which runs after G10-GO-2, G10-GO-4 and G10-DART-2 (section 3).

## 5. What each language's runtime needs

- **Go and Dart** (from 00261, PR #333, open): `SourceString`/`SinkString` and `sourceString`/`sinkString`, string sinks kept apart from int sinks. Not yet in main: the generator, the checker and the `type` field of the truth rows (00259). The two things the tables need beyond that: (a) a way to say which slots stay int (the selector flows above; §4.3 only says "a slot that the template types differently says so in the entry"); (b) the helper declarations of a row (`decls`: Go `func flowPick(x, y int) int`, Dart classes with `int` fields) are int-typed, so a string entry repeats them with string types. 54 Go rows and 49 Dart rows have a `decls` block (106 Rust rows), and the cost of repeating it is included in `rewrite`. A `{T}` placeholder for the value type in `decls` and `body` would remove most of that text; it is a decision for 00259, not for this plan.
- **Rust** (from 00262): `source_string()` and `sink_string(&str)` in the Rust runtime, which is part of the shared Rust input hash. The first Rust pull request that adds a string variant changes the hash, so every fixture is taken again once in CI; the take was 48 s at 333 fixtures (CI-TIME.md), so the whole job stays far under the 10 minute budget. Two Rust-specific costs: `String` is not `Copy`, so a row that copies (`let y = x; ... x = ...`, `move` closures, `&` patterns) needs `.clone()` or `&str`; and bodies spell `i64`, which is why 183 Rust `string` rows are mostly `rewrite`. Rust `String` flows through `format!`/`println!` hold their own text, so the string-specific trap rows are the most interesting new truth (the value reaches the formatted text, not only its length).

## 6. The rows

One line per row id. `~lines` is the estimate of section 1; `int-only` notes are the reasons that go into the rows.


### Go (164 rows)

| row | category | class | ~lines | note |
|---|---|---|---:|---|
| `AssignStmt#assign` | statements | string | 3 | type-agnostic |
| `AssignStmt#comma-ok` | statements | string | 14 | type-agnostic; selector flow `comma-ok-key` keeps the int source (own body) |
| `AssignStmt#define` | statements | string | 3 | type-agnostic |
| `AssignStmt#multi` | statements | string | 1 | type-agnostic |
| `AssignStmt#op` | statements | string | 12 | string-specific: `+=` concatenates; the `<<=` line is dropped from the string body |
| `AssignStmt#tuple-call` | statements | string | 14 | type-agnostic (own body) |
| `BlockStmt#-` | statements | string | 2 | type-agnostic |
| `BranchStmt#break` | statements | string | 20 | type-agnostic; selector flow `break-cond` keeps the int source (own body) |
| `BranchStmt#break-in-switch` | statements | string | 25 | type-agnostic; selector flow `switch-break-cond` keeps the int source (own body) |
| `BranchStmt#break-label` | statements | string | 22 | type-agnostic; selector flow `label-break-cond` keeps the int source (own body) |
| `BranchStmt#continue` | statements | string | 18 | type-agnostic; selector flow `continue-cond` keeps the int source (own body) |
| `BranchStmt#continue-label` | statements | string | 20 | type-agnostic; selector flow `label-continue-cond` keeps the int source (own body) |
| `BranchStmt#fallthrough` | statements | string | 20 | type-agnostic; selector flow `fallthrough-cond` keeps the int source (own body) |
| `BranchStmt#goto-label` | statements | string | 3 | type-agnostic; selector flow `goto-cond` keeps the int source |
| `CaseClause#expression` | statements | string | 21 | type-agnostic; selector flow `case-expr` keeps the int source (own body) |
| `CaseClause#type` | statements | string | 22 | type-agnostic; selector flow `type-select` keeps the int source (own body) |
| `CommClause#default-first` | statements | string | 21 | type-agnostic (own body) |
| `CommClause#nil-channel` | statements | string | 16 | type-agnostic (own body) |
| `CommClause#recv-assign` | statements | string | 12 | type-agnostic (own body) |
| `CommClause#recv-ok` | statements | string | 24 | type-agnostic (own body) |
| `CommClause#recv-value` | statements | string | 15 | type-agnostic (own body) |
| `CommClause#send` | statements | string | 19 | type-agnostic (own body) |
| `CommClause#send-handoff` | statements | string | 19 | type-agnostic (own body) |
| `DeclStmt#var` | statements | string | 1 | type-agnostic |
| `DeferStmt#args` | statements | string | 17 | type-agnostic (own body) |
| `DeferStmt#basic` | statements | string | 17 | type-agnostic (own body) |
| `DeferStmt#loop` | statements | string | 18 | type-agnostic (own body) |
| `DeferStmt#named-result` | statements | string | 15 | type-agnostic (own body) |
| `DeferStmt#panic` | statements | string | 16 | type-agnostic (own body) |
| `DeferStmt#recover-indirect` | statements | string | 24 | type-agnostic (own body) |
| `ExprStmt#builtin` | statements | string | 8 | type-agnostic (own body) |
| `ExprStmt#call` | statements | string | 14 | type-agnostic (own body) |
| `ExprStmt#receive` | statements | string | 12 | type-agnostic (own body) |
| `ForStmt#bare` | statements | string | 20 | type-agnostic; selector flow `count` keeps the int source (own body) |
| `ForStmt#cond` | statements | string | 17 | type-agnostic; selector flow `count` keeps the int source (own body) |
| `ForStmt#infinite` | statements | string | 18 | type-agnostic; selector flow `count` keeps the int source (own body) |
| `ForStmt#loopvar-closure` | statements | string | 12 | type-agnostic (own body) |
| `ForStmt#three-clause` | statements | string | 15 | type-agnostic; selector flow `count` keeps the int source (own body) |
| `GoStmt#args` | statements | string | 13 | type-agnostic (own body) |
| `GoStmt#basic` | statements | string | 14 | type-agnostic (own body) |
| `GoStmt#closure` | statements | string | 13 | type-agnostic (own body) |
| `IfStmt#chain` | statements | string | 19 | type-agnostic; selector flow `chain-cond` keeps the int source (own body) |
| `IfStmt#else` | statements | string | 16 | type-agnostic; selector flow `else-cond` keeps the int source (own body) |
| `IfStmt#if` | statements | string | 3 | type-agnostic; selector flow `if-cond` keeps the int source |
| `IfStmt#init` | statements | string | 15 | type-agnostic; selector flow `init-cond` keeps the int source (own body) |
| `IncDecStmt#dec` | statements | int-only | 2 | `++` and `--` apply to numbers only |
| `IncDecStmt#deref` | statements | int-only | 2 | `++` and `--` apply to numbers only |
| `IncDecStmt#inc` | statements | int-only | 2 | `++` and `--` apply to numbers only |
| `IncDecStmt#map` | statements | int-only | 2 | `++` and `--` apply to numbers only |
| `IncDecStmt#once` | statements | int-only | 2 | `++` and `--` apply to numbers only |
| `RangeStmt#array` | statements | string | 15 | type-agnostic (own body) |
| `RangeStmt#array-pointer` | statements | string | 16 | type-agnostic (own body) |
| `RangeStmt#chan` | statements | string | 15 | type-agnostic (own body) |
| `RangeStmt#func-iterator` | statements | string | 17 | type-agnostic (own body) |
| `RangeStmt#int` | statements | int-only | 2 | `range n` ranges over an integer count; no string form of this syntax |
| `RangeStmt#loopvar-closure` | statements | string | 13 | type-agnostic (own body) |
| `RangeStmt#map` | statements | string | 17 | type-agnostic (own body) |
| `RangeStmt#slice` | statements | string | 15 | type-agnostic (own body) |
| `RangeStmt#string` | statements | string | 14 | string-specific: ranges over the runes of the source string; sink the rune as a string (`string(ch)`) |
| `ReturnStmt#-` | statements | string | 18 | type-agnostic (own body) |
| `SelectStmt#default` | statements | string | 19 | type-agnostic (own body) |
| `SelectStmt#one-ready` | statements | string | 18 | type-agnostic (own body) |
| `SendStmt#buffered` | statements | string | 11 | type-agnostic (own body) |
| `SendStmt#func-value` | statements | string | 15 | type-agnostic (own body) |
| `SendStmt#handoff` | statements | string | 13 | type-agnostic (own body) |
| `SwitchStmt#tag` | statements | string | 20 | type-agnostic; selector flow `tag-select` keeps the int source (own body) |
| `SwitchStmt#tagless` | statements | string | 20 | type-agnostic; selector flow `tagless-cond` keeps the int source (own body) |
| `TypeSwitchStmt#-` | statements | string | 16 | type-agnostic (own body) |
| `BinaryExpr#amp` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#amp-amp` | expressions | string | 3 | type-agnostic; selector flow `short-circuit` keeps the int source |
| `BinaryExpr#amp-caret` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#bang-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#bar` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#bar-bar` | expressions | string | 3 | type-agnostic; selector flow `short-circuit` keeps the int source |
| `BinaryExpr#caret` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#eq-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#gt` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#gt-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#gt-gt` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#lt` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#lt-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpr#lt-lt` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#minus` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#percent` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#plus` | expressions | string | 11 | string-specific: `+` concatenates; `left`/`right` are the same flows with string operands |
| `BinaryExpr#slash` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `BinaryExpr#star` | expressions | int-only | 2 | arithmetic or bitwise operator on numbers; Go defines no such operator for strings |
| `CallExpr#builtin` | expressions | string | 14 | type-agnostic (own body) |
| `CallExpr#closure` | expressions | string | 14 | type-agnostic (own body) |
| `CallExpr#conversion` | expressions | string | 10 | string-specific: `[]byte(s)` / `string(b)` (or a named string type) instead of the int conversions |
| `CallExpr#func-value` | expressions | string | 15 | type-agnostic (own body) |
| `CallExpr#function` | expressions | string | 14 | type-agnostic (own body) |
| `CallExpr#interface-method` | expressions | string | 18 | type-agnostic (own body) |
| `CallExpr#method` | expressions | string | 16 | type-agnostic (own body) |
| `CallExpr#variadic` | expressions | string | 19 | type-agnostic (own body) |
| `CompositeLit#address` | expressions | string | 8 | type-agnostic (own body) |
| `CompositeLit#array` | expressions | string | 13 | type-agnostic (own body) |
| `CompositeLit#elided` | expressions | string | 8 | type-agnostic (own body) |
| `CompositeLit#map` | expressions | string | 19 | type-agnostic (own body) |
| `CompositeLit#slice` | expressions | string | 19 | type-agnostic (own body) |
| `CompositeLit#struct` | expressions | string | 14 | type-agnostic (own body) |
| `FuncLit#call` | expressions | string | 13 | type-agnostic (own body) |
| `FuncLit#closure` | expressions | string | 13 | type-agnostic (own body) |
| `FuncLit#immediate` | expressions | string | 13 | type-agnostic (own body) |
| `FuncLit#returned` | expressions | string | 16 | type-agnostic (own body) |
| `Ident#shadow` | expressions | string | 1 | type-agnostic |
| `IndexExpr#array` | expressions | string | 21 | type-agnostic (own body) |
| `IndexExpr#generic-func` | expressions | string | 12 | type-agnostic (own body) |
| `IndexExpr#generic-type` | expressions | string | 13 | type-agnostic (own body) |
| `IndexExpr#map` | expressions | string | 21 | type-agnostic; selector flows `map-read-key`, `map-write-key` keep the int source (own body) |
| `IndexExpr#slice` | expressions | string | 14 | type-agnostic; selector flow `slice-index` keeps the int source (own body) |
| `IndexExpr#string` | expressions | string | 12 | string-specific: `s[i]` is a byte; the string body slices (`s[:n]`), keeping the digits of the source |
| `IndexListExpr#func` | expressions | string | 15 | type-agnostic (own body) |
| `IndexListExpr#type` | expressions | string | 13 | type-agnostic (own body) |
| `KeyValueExpr#field` | expressions | string | 8 | type-agnostic (own body) |
| `KeyValueExpr#index` | expressions | string | 7 | type-agnostic (own body) |
| `KeyValueExpr#map` | expressions | string | 14 | type-agnostic; selector flow `map-key` keeps the int source (own body) |
| `SelectorExpr#field` | expressions | string | 15 | type-agnostic (own body) |
| `SelectorExpr#method-expr` | expressions | string | 17 | type-agnostic (own body) |
| `SelectorExpr#method-value` | expressions | string | 16 | type-agnostic (own body) |
| `SelectorExpr#promoted` | expressions | string | 28 | type-agnostic (own body) |
| `SliceExpr#array` | expressions | string | 13 | type-agnostic (own body) |
| `SliceExpr#string` | expressions | string | 12 | string-specific: substring `s[a:b]`; the slice must keep the digits to be seen (§4.3) |
| `SliceExpr#three-index` | expressions | string | 11 | type-agnostic (own body) |
| `SliceExpr#two-index` | expressions | string | 13 | type-agnostic (own body) |
| `StarExpr#method` | expressions | string | 17 | type-agnostic (own body) |
| `StarExpr#read` | expressions | string | 2 | type-agnostic |
| `StarExpr#write` | expressions | string | 2 | type-agnostic |
| `TypeAssertExpr#comma-ok` | expressions | string | 16 | type-agnostic (own body) |
| `TypeAssertExpr#interface` | expressions | string | 21 | type-agnostic (own body) |
| `TypeAssertExpr#panic` | expressions | string | 11 | type-agnostic (own body) |
| `UnaryExpr#amp` | expressions | string | 1 | type-agnostic |
| `UnaryExpr#bang` | expressions | int-only | 2 | `!` takes a bool; the row has no string operand |
| `UnaryExpr#caret` | expressions | int-only | 2 | numeric unary operator; Go defines it for numbers only |
| `UnaryExpr#lt-minus` | expressions | string | 22 | type-agnostic (own body) |
| `UnaryExpr#minus` | expressions | int-only | 2 | numeric unary operator; Go defines it for numbers only |
| `UnaryExpr#plus` | expressions | int-only | 2 | numeric unary operator; Go defines it for numbers only |
| `FuncDecl#plain` | declarations | string | 21 | type-agnostic (own body) |
| `FuncDecl#pointer-receiver` | declarations | string | 19 | type-agnostic (own body) |
| `FuncDecl#value-receiver` | declarations | string | 22 | type-agnostic (own body) |
| `GenDecl#var-group` | declarations | string | 2 | type-agnostic |
| `TypeSpec#defined` | declarations | string | 15 | type-agnostic (own body) |
| `TypeSpec#generic` | declarations | string | 15 | type-agnostic (own body) |
| `ArrayType#-` | types | string | 8 | type-agnostic (own body) |
| `FuncType#param` | types | string | 15 | type-agnostic (own body) |
| `FuncType#value` | types | string | 13 | type-agnostic (own body) |
| `InterfaceType#dynamic` | types | string | 28 | type-agnostic (own body) |
| `StructType#embedded-interface` | types | string | 19 | type-agnostic (own body) |
| `StructType#interface` | types | string | 19 | type-agnostic (own body) |
| `StructType#pointer` | types | string | 18 | type-agnostic (own body) |
| `StructType#shadow` | types | string | 19 | type-agnostic (own body) |
| `errors-as` | traps | string | 29 | type-agnostic (own body) |
| `errors-is` | traps | string | 24 | type-agnostic (own body) |
| `errors-unwrap` | traps | string | 27 | type-agnostic (own body) |
| `fmt-error` | traps | string | 17 | string-specific: the formatted text carries the value; the string sink reads the text itself, not `len(s)` |
| `fmt-format` | traps | string | 17 | string-specific: the formatted text carries the value; the string sink reads the text itself, not `len(s)` |
| `fmt-gostring` | traps | string | 17 | string-specific: the formatted text carries the value; the string sink reads the text itself, not `len(s)` |
| `fmt-string` | traps | string | 17 | string-specific: the formatted text carries the value; the string sink reads the text itself, not `len(s)` |
| `slices-indexfunc` | traps | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `slices-sortfunc` | traps | string | 13 | type-agnostic (own body) |
| `sort-search` | traps | int-only | 2 | `sort.Search` searches an int index range with an int threshold; the flow is the int `k` |
| `sort-slice` | traps | string | 13 | type-agnostic (own body) |
| `sort-sort` | traps | string | 25 | type-agnostic (own body) |
| `strings-map` | traps | string | 14 | string-specific: the source string goes through the `strings.Map` callback; sink the mapped string |

### Dart (214 rows)

| row | category | class | ~lines | note |
|---|---|---|---:|---|
| `AssertStatement#-` | statements | string | 15 | type-agnostic; selector flow `assert-cond` keeps the int source (own body) |
| `Block#-` | statements | string | 1 | type-agnostic |
| `BreakStatement#labeled` | statements | string | 21 | type-agnostic; selector flow `break-outer-cond` keeps the int source (own body) |
| `BreakStatement#unlabeled` | statements | string | 16 | type-agnostic; selector flow `break-cond` keeps the int source (own body) |
| `CaseClause#-` | statements | string | 16 | type-agnostic; selector flow `caseclause-scrutinee` keeps the int source (own body) |
| `CatchClause#-` | statements | string | 23 | type-agnostic; selector flow `catch-cond` keeps the int source (own body) |
| `CatchClauseParameter#-` | statements | string | 12 | type-agnostic (own body) |
| `ContinueStatement#do-while` | statements | string | 18 | type-agnostic; selector flow `continue-do-cond` keeps the int source (own body) |
| `ContinueStatement#labeled` | statements | string | 21 | type-agnostic; selector flow `continue-outer-cond` keeps the int source (own body) |
| `ContinueStatement#unlabeled` | statements | string | 16 | type-agnostic; selector flow `continue-cond` keeps the int source (own body) |
| `DoStatement#-` | statements | string | 15 | type-agnostic; selector flow `do-cond` keeps the int source (own body) |
| `ForEachPartsWithDeclaration#-` | statements | string | 15 | type-agnostic (own body) |
| `ForEachPartsWithIdentifier#-` | statements | string | 15 | type-agnostic; selector flow `foreachid-cond` keeps the int source (own body) |
| `ForEachPartsWithPattern#-` | statements | string | 1 | type-agnostic |
| `ForPartsWithDeclarations#-` | statements | string | 4 | type-agnostic; selector flow `forparts-cond` keeps the int source |
| `ForPartsWithExpression#-` | statements | string | 15 | type-agnostic; selector flow `forexpr-cond` keeps the int source (own body) |
| `ForStatement#await-for` | statements | string | 23 | type-agnostic; selector flow `awaitfor-cond` keeps the int source (own body) |
| `ForStatement#for-3` | statements | string | 13 | type-agnostic; selector flow `for3-cond` keeps the int source (own body) |
| `ForStatement#for-empty` | statements | string | 18 | type-agnostic; selector flow `forempty-cond` keeps the int source (own body) |
| `ForStatement#for-in` | statements | string | 16 | type-agnostic; selector flow `forin-cond` keeps the int source (own body) |
| `ForStatement#for-pattern` | statements | string | 4 | type-agnostic; selector flow `forpat-cond` keeps the int source |
| `FunctionDeclarationStatement#-` | statements | string | 14 | type-agnostic (own body) |
| `IfStatement#case` | statements | string | 3 | type-agnostic; selector flow `ifcase-cond` keeps the int source |
| `IfStatement#chain` | statements | string | 20 | type-agnostic; selector flows `chain-cond`, `chain-cond2` keep the int source (own body) |
| `IfStatement#else` | statements | string | 15 | type-agnostic; selector flow `else-cond` keeps the int source (own body) |
| `IfStatement#if` | statements | string | 3 | type-agnostic; selector flow `if-cond` keeps the int source |
| `LabeledStatement#-` | statements | string | 3 | type-agnostic; selector flow `labeled-cond` keeps the int source |
| `ReturnStatement#-` | statements | string | 19 | type-agnostic; selector flow `return-cond` keeps the int source (own body) |
| `SwitchCase#basic` | statements | string | 17 | type-agnostic (own body) |
| `SwitchDefault#-` | statements | string | 16 | type-agnostic (own body) |
| `SwitchPatternCase#basic` | statements | string | 20 | type-agnostic; selector flow `patcase-scrutinee` keeps the int source (own body) |
| `SwitchPatternCase#guard` | statements | string | 20 | type-agnostic; selector flow `guard-cond` keeps the int source (own body) |
| `SwitchStatement#continue-label` | statements | string | 22 | type-agnostic; selector flow `cont-cond` keeps the int source (own body) |
| `SwitchStatement#old-style` | statements | string | 23 | type-agnostic; selector flow `old-scrutinee` keeps the int source (own body) |
| `SwitchStatement#pattern` | statements | string | 20 | type-agnostic; selector flow `switch-scrutinee` keeps the int source (own body) |
| `TryStatement#catch` | statements | string | 18 | type-agnostic; selector flow `try-cond` keeps the int source (own body) |
| `TryStatement#catch-finally` | statements | string | 23 | type-agnostic; selector flow `cf-cond` keeps the int source (own body) |
| `TryStatement#finally` | statements | string | 4 | type-agnostic; selector flow `finally-cond` keeps the int source |
| `TryStatement#finally-return-return` | statements | string | 28 | type-agnostic; selector flow `frr-cond` keeps the int source (own body) |
| `TryStatement#finally-return-throw` | statements | string | 34 | type-agnostic; selector flow `frt-cond` keeps the int source (own body) |
| `TryStatement#on-catch` | statements | string | 17 | type-agnostic; selector flow `thrown-cond` keeps the int source (own body) |
| `VariableDeclarationStatement#-` | statements | string | 1 | type-agnostic |
| `WhileStatement#-` | statements | string | 15 | type-agnostic; selector flow `while-cond` keeps the int source (own body) |
| `AdjacentStrings#-` | expressions | string | 10 | string-specific: adjacent literals `'v' '${a}'`; string sink reads the joined text, no `int.parse` |
| `ArgumentList#-` | expressions | string | 14 | type-agnostic (own body) |
| `AsExpression#-` | expressions | string | 8 | type-agnostic (own body) |
| `AssignmentExpression#amp-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#bar-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#caret-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#compound` | expressions | string | 2 | type-agnostic |
| `AssignmentExpression#eq` | expressions | string | 1 | type-agnostic |
| `AssignmentExpression#gt-gt-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#gt-gt-gt-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#index` | expressions | string | 2 | type-agnostic; selector flow `index-select` keeps the int source |
| `AssignmentExpression#lt-lt-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#minus-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#null-assign` | expressions | string | 26 | type-agnostic; selector flow `cond` keeps the int source (own body) |
| `AssignmentExpression#percent-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#plus-eq` | expressions | string | 10 | string-specific: `+=` concatenates; `num`/`toInt()` dropped |
| `AssignmentExpression#property` | expressions | string | 40 | type-agnostic (own body) |
| `AssignmentExpression#question-question-eq` | expressions | string | 11 | type-agnostic; selector flow `cond` keeps the int source (own body) |
| `AssignmentExpression#setter` | expressions | string | 43 | type-agnostic (own body) |
| `AssignmentExpression#slash-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `AssignmentExpression#star-eq` | expressions | string | 25 | string: `String * int` repeats a string; only the left operand's flow is a string, the count stays an int selector (§4.1 decision 2) |
| `AssignmentExpression#tilde-slash-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment; `String` has no such operator |
| `BinaryExpression#amp` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#amp-amp` | expressions | string | 3 | type-agnostic; selector flow `short-circuit` keeps the int source |
| `BinaryExpression#bang-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpression#bar` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#bar-bar` | expressions | string | 3 | type-agnostic; selector flow `short-circuit` keeps the int source |
| `BinaryExpression#caret` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#eq-eq` | expressions | string | 25 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `BinaryExpression#gt` | expressions | int-only | 2 | `<`, `>`, `<=`, `>=` are defined on `num`, not on `String` |
| `BinaryExpression#gt-eq` | expressions | int-only | 2 | `<`, `>`, `<=`, `>=` are defined on `num`, not on `String` |
| `BinaryExpression#gt-gt` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#gt-gt-gt` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#lt` | expressions | int-only | 2 | `<`, `>`, `<=`, `>=` are defined on `num`, not on `String` |
| `BinaryExpression#lt-eq` | expressions | int-only | 2 | `<`, `>`, `<=`, `>=` are defined on `num`, not on `String` |
| `BinaryExpression#lt-lt` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#minus` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#percent` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#plus` | expressions | string | 9 | string-specific: `+` concatenates |
| `BinaryExpression#question-question` | expressions | string | 11 | type-agnostic; selector flow `cond` keeps the int source (own body) |
| `BinaryExpression#slash` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `BinaryExpression#star` | expressions | string | 25 | string: `String * int` repeats a string; only the left operand's flow is a string, the count stays an int selector (§4.1 decision 2) |
| `BinaryExpression#tilde-slash` | expressions | int-only | 2 | arithmetic or bitwise operator of `num`/`int`; `String` has no such operator |
| `CascadeExpression#-` | expressions | string | 49 | type-agnostic; selector flow `null-aware-cond` keeps the int source (own body) |
| `ConditionalExpression#-` | expressions | string | 3 | type-agnostic; selector flow `cond` keeps the int source |
| `ConstructorReference#-` | expressions | string | 1 | type-agnostic |
| `DotShorthandConstructorInvocation#-` | expressions | string | 12 | type-agnostic (own body) |
| `DotShorthandInvocation#-` | expressions | string | 17 | type-agnostic (own body) |
| `DotShorthandPropertyAccess#-` | expressions | string | 14 | type-agnostic (own body) |
| `ExtensionOverride#-` | expressions | string | 1 | type-agnostic |
| `ForElement#await-for` | expressions | string | 12 | type-agnostic (own body) |
| `ForElement#for-3` | expressions | string | 10 | type-agnostic (own body) |
| `ForElement#for-in` | expressions | string | 11 | type-agnostic; selector flow `for-in-cond` keeps the int source (own body) |
| `ForElement#for-pattern` | expressions | string | 1 | type-agnostic |
| `FunctionExpression#-` | expressions | string | 18 | type-agnostic (own body) |
| `FunctionExpressionInvocation#-` | expressions | string | 19 | type-agnostic; selector flow `callee-choice` keeps the int source (own body) |
| `FunctionReference#-` | expressions | string | 13 | type-agnostic (own body) |
| `IfElement#case` | expressions | string | 11 | type-agnostic; selector flow `case-test` keeps the int source (own body) |
| `IfElement#if` | expressions | string | 3 | type-agnostic; selector flow `ifel-cond` keeps the int source |
| `ImplicitCallReference#-` | expressions | string | 40 | type-agnostic (own body) |
| `IndexExpression#-` | expressions | string | 1 | type-agnostic |
| `InstanceCreationExpression#const` | expressions | string | 1 | type-agnostic |
| `InstanceCreationExpression#implicit` | expressions | string | 1 | type-agnostic |
| `InstanceCreationExpression#new` | expressions | string | 1 | type-agnostic |
| `IsExpression#-` | expressions | int-only | 2 | the flow is an int selector choosing which runtime type is tested (`>= 0`, `& 1`); no string meaning |
| `ListLiteral#-` | expressions | string | 2 | type-agnostic |
| `MapLiteralEntry#-` | expressions | string | 10 | type-agnostic; selector flow `entry-lookup` keeps the int source (own body) |
| `MethodInvocation#call-object` | expressions | string | 39 | type-agnostic (own body) |
| `MethodInvocation#cascade` | expressions | string | 39 | type-agnostic (own body) |
| `MethodInvocation#function` | expressions | string | 12 | type-agnostic (own body) |
| `MethodInvocation#implicit-call` | expressions | string | 39 | type-agnostic (own body) |
| `MethodInvocation#method` | expressions | string | 42 | type-agnostic (own body) |
| `MethodInvocation#null-aware` | expressions | string | 42 | type-agnostic; selector flow `null-aware-cond` keeps the int source (own body) |
| `NamedArgument#-` | expressions | string | 14 | type-agnostic (own body) |
| `NullAwareElement#-` | expressions | string | 11 | type-agnostic; selector flow `null-aware-cond` keeps the int source (own body) |
| `ParenthesizedExpression#-` | expressions | string | 1 | type-agnostic |
| `PatternAssignment#-` | expressions | string | 1 | type-agnostic |
| `PostfixExpression#bang` | expressions | string | 8 | type-agnostic (own body) |
| `PostfixExpression#minus-minus` | expressions | int-only | 2 | `++` and `--` apply to `num` only |
| `PostfixExpression#plus-plus` | expressions | int-only | 2 | `++` and `--` apply to `num` only |
| `PrefixExpression#bang` | expressions | int-only | 2 | `!` takes a bool; the row has no string operand |
| `PrefixExpression#minus` | expressions | int-only | 2 | numeric prefix operator; `String` has none |
| `PrefixExpression#minus-minus` | expressions | int-only | 2 | numeric prefix operator; `String` has none |
| `PrefixExpression#plus-plus` | expressions | int-only | 2 | numeric prefix operator; `String` has none |
| `PrefixExpression#tilde` | expressions | int-only | 2 | numeric prefix operator; `String` has none |
| `PrefixedIdentifier#-` | expressions | string | 39 | type-agnostic (own body) |
| `PropertyAccess#getter` | expressions | string | 23 | type-agnostic (own body) |
| `PropertyAccess#null-aware` | expressions | string | 24 | type-agnostic; selector flow `null-aware-cond` keeps the int source (own body) |
| `PropertyAccess#setter` | expressions | string | 1 | type-agnostic |
| `RecordLiteral#-` | expressions | string | 2 | type-agnostic |
| `RecordLiteralNamedField#-` | expressions | string | 2 | type-agnostic |
| `RethrowExpression#-` | expressions | string | 16 | type-agnostic (own body) |
| `SetOrMapLiteral#map` | expressions | string | 10 | type-agnostic; selector flow `map-key` keeps the int source (own body) |
| `SetOrMapLiteral#set` | expressions | string | 10 | type-agnostic (own body) |
| `SpreadElement#-` | expressions | string | 2 | type-agnostic |
| `StringInterpolation#-` | expressions | string | 11 | string-specific: interpolation calls `toString()`; string sink reads the text, no `int.parse` |
| `SuperExpression#-` | expressions | string | 22 | type-agnostic (own body) |
| `SwitchExpression#basic` | expressions | string | 4 | type-agnostic; selector flow `expr-scrutinee` keeps the int source |
| `SwitchExpression#guard` | expressions | string | 16 | type-agnostic; selector flow `guard-scrutinee` keeps the int source (own body) |
| `ThisExpression#-` | expressions | string | 18 | type-agnostic (own body) |
| `ThrowExpression#expression` | expressions | string | 14 | type-agnostic (own body) |
| `ThrowExpression#statement` | expressions | string | 12 | type-agnostic (own body) |
| `BlockClassBody#-` | declarations | string | 17 | type-agnostic (own body) |
| `BlockEnumBody#-` | declarations | string | 1 | type-agnostic |
| `BlockFunctionBody#async` | declarations | string | 12 | type-agnostic (own body) |
| `BlockFunctionBody#async-star` | declarations | string | 15 | type-agnostic (own body) |
| `BlockFunctionBody#sync` | declarations | string | 12 | type-agnostic (own body) |
| `BlockFunctionBody#sync-star` | declarations | string | 15 | type-agnostic (own body) |
| `ClassDeclaration#-` | declarations | string | 15 | type-agnostic (own body) |
| `ClassTypeAlias#-` | declarations | string | 1 | type-agnostic |
| `ConstructorDeclaration#const` | declarations | string | 1 | type-agnostic |
| `ConstructorDeclaration#factory` | declarations | string | 1 | type-agnostic |
| `ConstructorDeclaration#generative` | declarations | string | 1 | type-agnostic |
| `ConstructorDeclaration#initializer-list` | declarations | string | 13 | type-agnostic (own body) |
| `ConstructorDeclaration#redirecting-factory` | declarations | string | 1 | type-agnostic |
| `ConstructorDeclaration#super-parameters` | declarations | string | 1 | type-agnostic |
| `ConstructorFieldInitializer#-` | declarations | string | 1 | type-agnostic |
| `ConstructorName#-` | declarations | string | 8 | type-agnostic (own body) |
| `DeclaredIdentifier#-` | declarations | string | 11 | type-agnostic (own body) |
| `EnumConstantArguments#-` | declarations | string | 1 | type-agnostic |
| `EnumConstantDeclaration#-` | declarations | string | 1 | type-agnostic |
| `EnumDeclaration#-` | declarations | int-only | 2 | the flow is an int selector (`& 1`) picking an enum value; `index` is an int |
| `ExpressionFunctionBody#-` | declarations | string | 9 | type-agnostic (own body) |
| `ExtendsClause#-` | declarations | string | 18 | type-agnostic (own body) |
| `ExtensionDeclaration#-` | declarations | string | 1 | type-agnostic |
| `ExtensionOnClause#-` | declarations | string | 1 | type-agnostic |
| `ExtensionTypeDeclaration#-` | declarations | string | 1 | type-agnostic |
| `FieldDeclaration#-` | declarations | string | 13 | type-agnostic (own body) |
| `FieldFormalParameter#-` | declarations | string | 1 | type-agnostic |
| `FormalParameterDefaultClause#-` | declarations | string | 16 | type-agnostic (own body) |
| `FormalParameterList#-` | declarations | string | 14 | type-agnostic (own body) |
| `FunctionDeclaration#-` | declarations | string | 12 | type-agnostic (own body) |
| `MethodDeclaration#getter` | declarations | string | 17 | type-agnostic (own body) |
| `MethodDeclaration#method` | declarations | string | 15 | type-agnostic (own body) |
| `MethodDeclaration#operator` | declarations | string | 19 | type-agnostic (own body) |
| `MethodDeclaration#setter` | declarations | string | 21 | type-agnostic (own body) |
| `MixinDeclaration#-` | declarations | string | 16 | type-agnostic (own body) |
| `MixinOnClause#-` | declarations | string | 1 | type-agnostic |
| `PatternVariableDeclaration#-` | declarations | string | 1 | type-agnostic |
| `PrimaryConstructorBody#-` | declarations | string | 1 | type-agnostic |
| `PrimaryConstructorDeclaration#-` | declarations | string | 1 | type-agnostic |
| `PrimaryConstructorName#-` | declarations | string | 1 | type-agnostic |
| `RedirectingConstructorInvocation#-` | declarations | string | 1 | type-agnostic |
| `RegularFormalParameter#-` | declarations | string | 12 | type-agnostic (own body) |
| `SuperConstructorInvocation#-` | declarations | string | 1 | type-agnostic |
| `SuperFormalParameter#-` | declarations | string | 1 | type-agnostic |
| `TopLevelVariableDeclaration#-` | declarations | string | 10 | type-agnostic (own body) |
| `VariableDeclaration#-` | declarations | string | 1 | type-agnostic |
| `VariableDeclarationList#-` | declarations | string | 8 | string-specific: `x + B` concatenates |
| `WithClause#-` | declarations | string | 1 | type-agnostic |
| `AssignedVariablePattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `CastPattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `ConstantPattern#-` | patterns | string | 13 | type-agnostic; selector flow `constpat-decide` keeps the int source (own body) |
| `DeclaredVariablePattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `GuardedPattern#-` | patterns | string | 12 | type-agnostic (own body) |
| `ListPattern#-` | patterns | string | 1 | type-agnostic |
| `LogicalAndPattern#-` | patterns | string | 13 | type-agnostic; selector flow `andpat-decide` keeps the int source (own body) |
| `LogicalOrPattern#-` | patterns | string | 13 | type-agnostic; selector flow `orpat-decide` keeps the int source (own body) |
| `MapPattern#-` | patterns | string | 1 | type-agnostic |
| `MapPatternEntry#-` | patterns | string | 1 | type-agnostic |
| `NullAssertPattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `NullCheckPattern#-` | patterns | string | 13 | type-agnostic; selector flow `nullchk-decide` keeps the int source (own body) |
| `ObjectPattern#-` | patterns | string | 1 | type-agnostic |
| `PatternField#-` | patterns | string | 16 | type-agnostic (own body) |
| `RecordPattern#-` | patterns | string | 1 | type-agnostic |
| `RelationalPattern#-` | patterns | string | 13 | type-agnostic; selector flow `relpat-decide` keeps the int source (own body) |
| `RestPatternElement#-` | patterns | string | 1 | type-agnostic |
| `WhenClause#-` | patterns | string | 16 | type-agnostic; selector flow `when-guard` keeps the int source (own body) |
| `AwaitExpression#-` | async | string | 8 | type-agnostic (own body) |
| `YieldStatement#yield` | async | string | 15 | type-agnostic (own body) |
| `YieldStatement#yield-star` | async | string | 19 | type-agnostic (own body) |

### Rust (228 rows)

| row | category | class | ~lines | note |
|---|---|---|---:|---|
| `expressions/array-expr.ArrayExpression#list` | expressions | string | 2 | type-agnostic |
| `expressions/array-expr.ArrayExpression#repeat` | expressions | string | 1 | type-agnostic |
| `expressions/array-expr.IndexExpression#array` | expressions | string | 10 | type-agnostic; selector flow `select` keeps the int source (own body) |
| `expressions/array-expr.IndexExpression#index` | expressions | string | 18 | type-agnostic (own body) |
| `expressions/array-expr.IndexExpression#index-mut` | expressions | string | 25 | type-agnostic (own body) |
| `expressions/await-expr.AwaitExpression#-` | expressions | string | 27 | type-agnostic (own body) |
| `expressions/block-expr.AsyncBlockExpression#block` | expressions | string | 11 | type-agnostic (own body) |
| `expressions/block-expr.AsyncBlockExpression#move` | expressions | string | 11 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#drop-locals` | expressions | string | 24 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#drop-moved` | expressions | string | 29 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#drop-unwind` | expressions | string | 26 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#statement-temporary` | expressions | string | 21 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#tail-temporary` | expressions | string | 24 | type-agnostic (own body) |
| `expressions/block-expr.BlockExpression#value` | expressions | string | 9 | type-agnostic (own body) |
| `expressions/block-expr.UnsafeBlockExpression#-` | expressions | string | 9 | type-agnostic (own body) |
| `expressions/call-expr.CallExpression#constructor` | expressions | string | 9 | type-agnostic (own body) |
| `expressions/call-expr.CallExpression#fn` | expressions | string | 12 | type-agnostic (own body) |
| `expressions/call-expr.CallExpression#fn-pointer` | expressions | string | 13 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#fn` | expressions | string | 14 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#fn-mut` | expressions | string | 14 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#fn-once` | expressions | string | 14 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#move` | expressions | string | 13 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#return-type` | expressions | string | 12 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#std-iterator` | expressions | string | 22 | type-agnostic; selector flow `filter-threshold` keeps the int source (own body) |
| `expressions/closure-expr.ClosureExpression#std-option` | expressions | string | 21 | type-agnostic (own body) |
| `expressions/closure-expr.ClosureExpression#std-sort-by` | expressions | string | 13 | type-agnostic (own body) |
| `expressions/field-expr.FieldExpression#deref` | expressions | string | 21 | type-agnostic (own body) |
| `expressions/field-expr.FieldExpression#field` | expressions | string | 12 | type-agnostic (own body) |
| `expressions/grouped-expr.GroupedExpression#-` | expressions | string | 10 | type-agnostic (own body) |
| `expressions/if-expr.IfExpression#if` | expressions | string | 13 | type-agnostic; selector flow `if-cond` keeps the int source (own body) |
| `expressions/if-expr.IfExpression#if-let` | expressions | string | 17 | type-agnostic (own body) |
| `expressions/if-expr.IfExpression#if-let-or-pattern` | expressions | string | 22 | type-agnostic (own body) |
| `expressions/if-expr.IfExpression#if-let-temporary` | expressions | string | 31 | type-agnostic (own body) |
| `expressions/if-expr.IfExpression#let-chain` | expressions | string | 22 | type-agnostic (own body) |
| `expressions/loop-expr.BreakExpression#break` | expressions | string | 18 | type-agnostic; selector flow `break-cond` keeps the int source (own body) |
| `expressions/loop-expr.BreakExpression#break-label` | expressions | string | 21 | type-agnostic; selector flow `label-cond` keeps the int source (own body) |
| `expressions/loop-expr.BreakExpression#break-value` | expressions | string | 15 | type-agnostic; selector flow `value-cond` keeps the int source (own body) |
| `expressions/loop-expr.ContinueExpression#continue` | expressions | string | 18 | type-agnostic; selector flow `continue-cond` keeps the int source (own body) |
| `expressions/loop-expr.ContinueExpression#continue-label` | expressions | string | 22 | type-agnostic; selector flow `label-cond` keeps the int source (own body) |
| `expressions/loop-expr.InfiniteLoopExpression#loop` | expressions | string | 22 | type-agnostic; selector flow `loop-exit` keeps the int source (own body) |
| `expressions/loop-expr.InfiniteLoopExpression#loop-value` | expressions | string | 23 | type-agnostic; selector flow `value-exit` keeps the int source (own body) |
| `expressions/loop-expr.IteratorLoopExpression#for` | expressions | string | 13 | type-agnostic (own body) |
| `expressions/loop-expr.LabelBlockExpression#-` | expressions | string | 16 | type-agnostic; selector flow `block-cond` keeps the int source (own body) |
| `expressions/loop-expr.PredicateLoopExpression#while` | expressions | string | 19 | type-agnostic; selector flow `while-cond` keeps the int source (own body) |
| `expressions/loop-expr.PredicateLoopExpression#while-let` | expressions | string | 18 | type-agnostic (own body) |
| `expressions/loop-expr.PredicateLoopExpression#while-let-chain` | expressions | string | 23 | type-agnostic (own body) |
| `expressions/loop-expr.PredicateLoopExpression#while-let-or-pattern` | expressions | string | 23 | type-agnostic (own body) |
| `expressions/match-expr.MatchExpression#basic` | expressions | string | 17 | type-agnostic; selector flow `arm-select` keeps the int source (own body) |
| `expressions/match-expr.MatchExpression#binding` | expressions | string | 16 | type-agnostic (own body) |
| `expressions/match-expr.MatchExpression#guard` | expressions | string | 17 | type-agnostic; selector flow `guard-cond` keeps the int source (own body) |
| `expressions/match-expr.MatchExpression#guard-let-chain` | expressions | string | 23 | type-agnostic (own body) |
| `expressions/match-expr.MatchExpression#or-pattern` | expressions | string | 16 | type-agnostic (own body) |
| `expressions/match-expr.MatchExpression#range-pattern` | expressions | string | 16 | type-agnostic (own body) |
| `expressions/match-expr.MatchExpression#scrutinee-temporary` | expressions | string | 31 | type-agnostic (own body) |
| `expressions/method-call-expr.MethodCallExpression#auto-deref` | expressions | string | 26 | type-agnostic (own body) |
| `expressions/method-call-expr.MethodCallExpression#auto-ref` | expressions | string | 23 | type-agnostic (own body) |
| `expressions/method-call-expr.MethodCallExpression#inherent` | expressions | string | 24 | type-agnostic (own body) |
| `expressions/method-call-expr.MethodCallExpression#trait` | expressions | string | 23 | type-agnostic (own body) |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#amp` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#bar` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#caret` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#gt-gt` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#lt-lt` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#minus` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#percent` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#plus` | expressions | string | 26 | string-specific: `String + &str` (left moved, right borrowed); the overloaded `ovl-*` flows keep their user type |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#slash` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.ArithmeticOrLogicalExpression#star` | expressions | int-only | 2 | arithmetic or bitwise operator on integers; `String` implements none of these |
| `expressions/operator-expr.AssignmentExpression#drop-old` | expressions | string | 25 | type-agnostic (own body) |
| `expressions/operator-expr.AssignmentExpression#value` | expressions | string | 8 | type-agnostic (own body) |
| `expressions/operator-expr.BorrowExpression#raw-const` | expressions | string | 9 | type-agnostic (own body) |
| `expressions/operator-expr.BorrowExpression#raw-mut` | expressions | string | 10 | type-agnostic (own body) |
| `expressions/operator-expr.BorrowExpression#ref` | expressions | string | 8 | type-agnostic (own body) |
| `expressions/operator-expr.BorrowExpression#ref-mut` | expressions | string | 11 | type-agnostic (own body) |
| `expressions/operator-expr.ComparisonExpression#bang-eq` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.ComparisonExpression#eq-eq` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.ComparisonExpression#gt` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.ComparisonExpression#gt-eq` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.ComparisonExpression#lt` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.ComparisonExpression#lt-eq` | expressions | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `expressions/operator-expr.CompoundAssignmentExpression#amp-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#bar-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#caret-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#gt-gt-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#lt-lt-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#minus-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#percent-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#plus-eq` | expressions | string | 25 | string-specific: `String += &str` |
| `expressions/operator-expr.CompoundAssignmentExpression#slash-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.CompoundAssignmentExpression#star-eq` | expressions | int-only | 2 | compound arithmetic or bitwise assignment on integers; `String` implements none of these |
| `expressions/operator-expr.DereferenceExpression#builtin` | expressions | string | 9 | type-agnostic (own body) |
| `expressions/operator-expr.DereferenceExpression#deref` | expressions | string | 18 | type-agnostic (own body) |
| `expressions/operator-expr.DereferenceExpression#deref-mut` | expressions | string | 26 | type-agnostic (own body) |
| `expressions/operator-expr.LazyBooleanExpression#amp-amp` | expressions | int-only | 2 | operands are bools; the string would reach them only through a comparison |
| `expressions/operator-expr.LazyBooleanExpression#bar-bar` | expressions | int-only | 2 | operands are bools; the string would reach them only through a comparison |
| `expressions/operator-expr.NegationExpression#bang` | expressions | int-only | 2 | `-` and `!` apply to numbers (and `!` to bool); `String` implements `Neg`/`Not` for neither |
| `expressions/operator-expr.NegationExpression#minus` | expressions | int-only | 2 | `-` and `!` apply to numbers (and `!` to bool); `String` implements `Neg`/`Not` for neither |
| `expressions/operator-expr.TryPropagationExpression#option` | expressions | string | 24 | type-agnostic; selector flow `try-none` keeps the int source (own body) |
| `expressions/operator-expr.TryPropagationExpression#result` | expressions | string | 33 | type-agnostic; selector flow `try-early-return` keeps the int source (own body) |
| `expressions/operator-expr.TypeCastExpression#-` | expressions | int-only | 2 | `as` between numeric types; a `String` cannot be cast |
| `expressions/path-expr.PathExpression#-` | expressions | string | 13 | type-agnostic (own body) |
| `expressions/range-expr.RangeExpr#-` | expressions | string | 10 | type-agnostic (own body) |
| `expressions/range-expr.RangeFromExpr#-` | expressions | string | 8 | type-agnostic (own body) |
| `expressions/range-expr.RangeInclusiveExpr#-` | expressions | string | 12 | type-agnostic (own body) |
| `expressions/range-expr.RangeToExpr#-` | expressions | string | 8 | type-agnostic (own body) |
| `expressions/range-expr.RangeToInclusiveExpr#-` | expressions | string | 8 | type-agnostic (own body) |
| `expressions/return-expr.ReturnExpression#return` | expressions | string | 20 | type-agnostic; selector flow `return-skip` keeps the int source (own body) |
| `expressions/return-expr.ReturnExpression#return-value` | expressions | string | 19 | type-agnostic; selector flow `return-cond` keeps the int source (own body) |
| `expressions/struct-expr.StructExpression#base` | expressions | string | 15 | type-agnostic (own body) |
| `expressions/struct-expr.StructExpression#fields` | expressions | string | 14 | type-agnostic (own body) |
| `expressions/struct-expr.StructExpression#shorthand` | expressions | string | 14 | type-agnostic (own body) |
| `expressions/tuple-expr.TupleExpression#-` | expressions | string | 2 | type-agnostic |
| `expressions/tuple-expr.TupleIndexingExpression#-` | expressions | string | 2 | type-agnostic |
| `expressions/underscore-expr.UnderscoreExpression#-` | expressions | string | 22 | type-agnostic (own body) |
| `statements.ExpressionStatement#drop-value` | statements | string | 21 | type-agnostic (own body) |
| `statements.ExpressionStatement#item` | statements | string | 11 | type-agnostic (own body) |
| `statements.ExpressionStatement#with-block` | statements | string | 12 | type-agnostic; selector flow `block-cond` keeps the int source (own body) |
| `statements.LetStatement#deferred-init` | statements | string | 14 | type-agnostic; selector flow `init-cond` keeps the int source (own body) |
| `statements.LetStatement#let` | statements | string | 15 | type-agnostic (own body) |
| `statements.LetStatement#let-else` | statements | string | 18 | type-agnostic; selector flow `else-diverge` keeps the int source (own body) |
| `statements.LetStatement#named` | statements | string | 23 | type-agnostic (own body) |
| `statements.LetStatement#or-pattern` | statements | string | 16 | type-agnostic (own body) |
| `statements.LetStatement#wildcard` | statements | string | 21 | type-agnostic (own body) |
| `patterns.IdentifierPattern#at-binding` | patterns | string | 16 | type-agnostic (own body) |
| `patterns.IdentifierPattern#default-binding-mode` | patterns | string | 27 | type-agnostic (own body) |
| `patterns.IdentifierPattern#move` | patterns | string | 16 | type-agnostic (own body) |
| `patterns.IdentifierPattern#ref` | patterns | string | 16 | type-agnostic (own body) |
| `patterns.IdentifierPattern#ref-mut` | patterns | string | 21 | type-agnostic (own body) |
| `patterns.ReferencePattern#-` | patterns | string | 11 | type-agnostic (own body) |
| `patterns.RestPattern#-` | patterns | string | 8 | type-agnostic (own body) |
| `patterns.SlicePattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `patterns.StructPattern#-` | patterns | string | 13 | type-agnostic (own body) |
| `patterns.TuplePattern#-` | patterns | string | 9 | type-agnostic (own body) |
| `patterns.TupleStructPattern#-` | patterns | string | 10 | type-agnostic (own body) |
| `patterns.WildcardPattern#-` | patterns | string | 25 | type-agnostic (own body) |
| `items/enumerations.Enumeration#discriminant` | items | int-only | 2 | the flow is an int selector (`& 1`) picking a variant whose discriminant `as i64` is read |
| `items/enumerations.Enumeration#drop-fields` | items | string | 22 | type-agnostic (own body) |
| `items/external-blocks.ExternBlock#safe` | items | string | 35 | string: `extern "C"` signature with a string; the lint is allowed on that function or block only (§4.1 decision 3) |
| `items/external-blocks.ExternBlock#unsafe` | items | string | 35 | string: `extern "C"` signature with a string; the lint is allowed on that function or block only (§4.1 decision 3) |
| `items/functions.Function#async-fn` | items | string | 24 | type-agnostic (own body) |
| `items/functions.Function#basic` | items | string | 11 | type-agnostic (own body) |
| `items/functions.Function#const` | items | string | 9 | type-agnostic (own body) |
| `items/functions.Function#extern` | items | string | 35 | string: `extern "C"` signature with a string; the lint is allowed on that function or block only (§4.1 decision 3) |
| `items/functions.Function#unsafe` | items | string | 9 | type-agnostic (own body) |
| `items/functions.Function#unsafe-extern` | items | string | 35 | string: `extern "C"` signature with a string; the lint is allowed on that function or block only (§4.1 decision 3) |
| `items/functions.FunctionParamPattern#or-pattern` | items | string | 21 | type-agnostic (own body) |
| `items/functions.FunctionParamPattern#pattern` | items | string | 11 | type-agnostic (own body) |
| `items/functions.ShorthandSelf#by-mut-ref` | items | string | 15 | type-agnostic (own body) |
| `items/functions.ShorthandSelf#by-ref` | items | string | 13 | type-agnostic (own body) |
| `items/functions.ShorthandSelf#by-value` | items | string | 13 | type-agnostic (own body) |
| `items/functions.TypedSelf#box` | items | string | 13 | type-agnostic (own body) |
| `items/functions.TypedSelf#typed-ref` | items | string | 13 | type-agnostic (own body) |
| `items/generics.ConstParam#array-len` | items | string | 8 | type-agnostic (own body) |
| `items/generics.GenericParams#mixed` | items | string | 23 | type-agnostic (own body) |
| `items/generics.LifetimeWhereClauseItem#outlives` | items | string | 17 | type-agnostic (own body) |
| `items/generics.TypeParam#bound` | items | string | 30 | type-agnostic (own body) |
| `items/generics.TypeParam#default` | items | string | 22 | type-agnostic (own body) |
| `items/generics.TypeParam#generic-type` | items | string | 37 | type-agnostic (own body) |
| `items/implementations.InherentImpl#-` | items | string | 14 | type-agnostic (own body) |
| `items/implementations.TraitImpl#assoc-items` | items | string | 19 | type-agnostic (own body) |
| `items/implementations.TraitImpl#derive-clone` | items | string | 10 | type-agnostic (own body) |
| `items/implementations.TraitImpl#derive-debug` | items | string | 11 | string-specific: `{:?}` text of a struct holding a string; sink the text, not its length |
| `items/implementations.TraitImpl#derive-partial-eq` | items | string | 35 | string: the string source has an int sink (flow `sink_type: int`; §4.1 decision 1) |
| `items/implementations.TraitImpl#drop` | items | string | 10 | type-agnostic (own body) |
| `items/implementations.TraitImpl#override-default` | items | string | 34 | type-agnostic (own body) |
| `items/static-items.StaticItem#mut` | items | string | 12 | type-agnostic (own body) |
| `items/structs.StructStruct#drop-fields` | items | string | 17 | type-agnostic (own body) |
| `items/structs.TupleStruct#drop-fields` | items | string | 14 | type-agnostic (own body) |
| `items/traits.Trait#assoc-items` | items | string | 19 | type-agnostic (own body) |
| `items/traits.Trait#default-method` | items | string | 19 | type-agnostic (own body) |
| `items/traits.Trait#supertrait` | items | string | 22 | type-agnostic (own body) |
| `items/unions.Union#fields` | items | int-only | 2 | union fields overlap the same bytes (`i64`/`u64`); a `String` cannot be a union field without `ManuallyDrop` and has no bit overlap |
| `trait-bounds.TraitBound#multiple` | types | string | 28 | type-agnostic (own body) |
| `types/array.ArrayType#drop-elements` | types | string | 13 | type-agnostic (own body) |
| `types/function-pointer.BareFunctionType#basic` | types | string | 15 | type-agnostic (own body) |
| `types/function-pointer.BareFunctionType#qualified` | types | string | 35 | string: `extern "C"` signature with a string; the lint is allowed on that function or block only (§4.1 decision 3) |
| `types/impl-trait.ImplTraitTypeOneBound#return` | types | string | 21 | type-agnostic (own body) |
| `types/never.NeverType#diverge` | types | string | 15 | type-agnostic (own body) |
| `types/pointer.RawPointerType#borrowed` | types | string | 14 | string-specific: `*w += *r` becomes `w.push_str(&*r)` on a `String` |
| `types/pointer.ReferenceType#borrowed` | types | string | 12 | string-specific: `*w += *r` becomes `w.push_str(&*r)` on a `String` |
| `types/slice.SliceType#borrowed` | types | string | 11 | type-agnostic (own body) |
| `types/trait-object.TraitObjectType#send-bound` | types | string | 30 | type-agnostic (own body) |
| `types/trait-object.TraitObjectTypeOneBound#box` | types | string | 30 | type-agnostic (own body) |
| `types/trait-object.TraitObjectTypeOneBound#default-method` | types | string | 30 | type-agnostic (own body) |
| `types/trait-object.TraitObjectTypeOneBound#ref` | types | string | 30 | type-agnostic (own body) |
| `types/tuple.TupleType#drop-elements` | types | string | 13 | type-agnostic (own body) |
| `paths.QualifiedPathInExpression#qualified-call` | paths | string | 19 | type-agnostic (own body) |
| `attributes.OuterAttribute#derive` | attributes | string | 22 | type-agnostic (own body) |
| `conditional-compilation.CfgAttrAttribute#cfg` | attributes | string | 15 | type-agnostic (own body) |
| `conditional-compilation.CfgAttrAttribute#derive` | attributes | string | 22 | type-agnostic (own body) |
| `conditional-compilation.CfgAttribute#item` | attributes | string | 15 | type-agnostic (own body) |
| `conditional-compilation.CfgAttribute#match-arm` | attributes | string | 13 | type-agnostic (own body) |
| `conditional-compilation.CfgAttribute#statement` | attributes | string | 9 | type-agnostic (own body) |
| `conditional-compilation.CfgSelect#expression` | attributes | string | 10 | type-agnostic (own body) |
| `conditional-compilation.CfgSelect#item` | attributes | string | 25 | type-agnostic (own body) |
| `inline-assembly.DirSpec#in` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.DirSpec#lateout` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.DirSpec#out` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.DualDirSpec#inlateout` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.DualDirSpec#inout` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.DualDirSpecExpression#-` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.RegOperand#const` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `inline-assembly.RegOperand#label` | macros | int-only | 2 | asm operands are machine registers (`u64`, x86_64 only); a `String` cannot be an operand |
| `macros-by-example.MacroRulesDefinition#expansion` | macros | string | 15 | string-specific: the macro body adds (`$a + $b`); strings need `String + &str` (clone of a repeated `$e`) |
| `macros-by-example.MacroRulesDefinition#fragments` | macros | string | 18 | type-agnostic; selector flow `pat-fragment` keeps the int source (own body) |
| `macros-by-example.MacroRulesDefinition#hygiene` | macros | string | 16 | type-agnostic (own body) |
| `macros-by-example.MacroRulesDefinition#macro-export` | macros | string | 13 | type-agnostic (own body) |
| `macros-by-example.MacroRulesDefinition#macro-use` | macros | string | 15 | type-agnostic (own body) |
| `macros-by-example.MacroRulesDefinition#multiple-rules` | macros | string | 16 | type-agnostic (own body) |
| `macros-by-example.MacroRulesDefinition#recursive` | macros | string | 17 | string-specific: the macro body adds (`$a + $b`); strings need `String + &str` (clone of a repeated `$e`) |
| `macros-by-example.MacroRulesDefinition#repetition` | macros | string | 13 | string-specific: the macro body adds (`$a + $b`); strings need `String + &str` (clone of a repeated `$e`) |
| `macros-by-example.MacroRulesDefinition#shadowing` | macros | string | 15 | type-agnostic (own body) |
| `macros.MacroInvocation#expression` | macros | string | 13 | type-agnostic (own body) |
| `macros.MacroInvocation#item` | macros | string | 17 | type-agnostic (own body) |
| `macros.MacroInvocation#pattern` | macros | string | 14 | type-agnostic; selector flow `pattern-arm` keeps the int source (own body) |
| `macros.MacroInvocation#statement` | macros | string | 12 | type-agnostic (own body) |
| `assert` | traps | string | 29 | string-specific: the macro formats the value into text; the string sink reads the text |
| `assert-eq` | traps | string | 33 | string-specific: the macro formats the value into text; the string sink reads the text |
| `dbg` | traps | string | 25 | string-specific: the macro formats the value into text; the string sink reads the text |
| `format` | traps | string | 32 | string-specific: the macro formats the value into text; the string sink reads the text |
| `mpsc` | traps | string | 17 | type-agnostic (own body) |
| `mutex-arc` | traps | string | 21 | type-agnostic (own body) |
| `panic` | traps | string | 29 | string-specific: the macro formats the value into text; the string sink reads the text |
| `println` | traps | string | 32 | string-specific: the macro formats the value into text; the string sink reads the text |
| `thread-scope` | traps | string | 17 | type-agnostic (own body) |
| `thread-spawn` | traps | string | 13 | type-agnostic (own body) |
| `vec` | traps | string | 17 | type-agnostic (own body) |
| `write` | traps | string | 34 | string-specific: the macro formats the value into text; the string sink reads the text |
