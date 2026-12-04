# Dart traps

"Trap" here means grammar rows that tools often get wrong (goals stage 3, condition 5); it is not the `source: trap` rows of DESIGN.md §1.

The Dart syntax that tools most often get wrong (goals stage 3, condition 5), with the rows and
fixtures that show each one. `harness/traps/traps_test.go` greps the fixtures' own code (comments
and the probe wrapper removed, so the wrapper's `finally` / `rethrow` do not count) for each
trap's syntax and fails when a listed fixture lacks it, when a trap has no line, or when a line
names a fixture of a row it does not list. To add a trap, add a line here and a regexp there.

| trap | syntax | rows | fixtures |
|---|---|---|---|
| `cascade` | `..` | `CascadeExpression`, `MethodInvocation` | `cascadeexpression`, `methodinvocation--cascade` |
| `null-aware-cascade` | `?..` | `CascadeExpression` | `cascadeexpression` |
| `null-aware-member` | `?.` | `PropertyAccess`, `MethodInvocation` | `propertyaccess--null-aware`, `methodinvocation--null-aware` |
| `if-null` | `??` | `BinaryExpression` | `binaryexpression--question-question` |
| `null-aware-assign` | `??=` | `AssignmentExpression` | `assignmentexpression--null-assign`, `assignmentexpression--question-question-eq` |
| `null-assert` | `!` | `PostfixExpression` | `postfixexpression--bang` |
| `collection-if` | `[if (c) x]` | `IfElement` | `ifelement--if` |
| `collection-for` | `[for (...) x]` | `ForElement` | `forelement--for-in`, `forelement--for-3` |
| `null-aware-spread` | `...?` | `SpreadElement` | `spreadelement` |
| `pattern` | `case`, destructuring | `ObjectPattern`, `ListPattern`, `MapPattern`, `PatternVariableDeclaration` | `objectpattern`, `listpattern`, `mappattern`, `patternvariabledeclaration` |
| `record` | `(a, x: b)` | `RecordLiteral`, `RecordLiteralNamedField` | `recordliteral`, `recordliteralnamedfield` |
| `late` | `late` | `FieldDeclaration` | `fielddeclaration` |
| `getter` | `get` | `MethodDeclaration` | `methoddeclaration--getter` |
| `setter` | `set` | `MethodDeclaration` | `methoddeclaration--setter` |
| `operator` | `operator ==` ... | `MethodDeclaration` | `methoddeclaration--operator` |
| `call-method` | `call()` | `MethodInvocation`, `ImplicitCallReference` | `methodinvocation--call-object`, `methodinvocation--implicit-call`, `implicitcallreference` |
| `interpolation` | `'$x ${e}'` | `InterpolationString`, `StringInterpolation`, `InterpolationExpression` | `interpolationstring`, `stringinterpolation`, `interpolationexpression` |
| `factory` | `factory` | `ConstructorDeclaration` | `constructordeclaration--factory` |
| `redirecting-factory` | `factory C() = D;` | `ConstructorDeclaration` | `constructordeclaration--redirecting-factory` |
| `initializer-list` | `C() : x = 1` | `ConstructorDeclaration` | `constructordeclaration--initializer-list` |
| `super-parameter` | `super.x` | `ConstructorDeclaration` | `constructordeclaration--super-parameters` |
| `mixin` | `mixin M` | `MixinDeclaration`, `WithClause` | `mixindeclaration`, `withclause` |
| `extension-method` | `extension E on T` | `ExtensionDeclaration`, `ExtensionOverride` | `extensiondeclaration`, `extensionoverride` |
| `extension-type` | `extension type` | `ExtensionTypeDeclaration` | `extensiontypedeclaration` |
| `await` | `await` | `AwaitExpression`, `BlockFunctionBody` | `awaitexpression`, `blockfunctionbody--async` |
| `async-star` | `async*` | `BlockFunctionBody`, `YieldStatement` | `blockfunctionbody--async-star`, `yieldstatement--yield` |
| `sync-star` | `sync*` | `BlockFunctionBody`, `YieldStatement` | `blockfunctionbody--sync-star`, `yieldstatement--yield-star` |
| `await-for` | `await for` | `ForStatement`, `ForElement` | `forstatement--await-for`, `forelement--await-for` |
| `return-in-finally` | `finally { return }` | `TryStatement` | `trystatement--finally-return-return`, `trystatement--finally-return-throw` |
| `rethrow` | `rethrow` | `RethrowExpression` | `rethrowexpression` |
| `labeled-continue-in-switch` | `continue L;` | `SwitchStatement`, `SwitchCase` | `switchstatement--continue-label`, `switchcase--continue-label` |
| `assert` | `assert(c)` | `AssertStatement` | `assertstatement` |
