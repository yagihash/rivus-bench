# grammar/dart

Lists the syntax kinds of Dart: the `visitXxx` methods of `AstVisitor<R>` in the pinned
`analyzer` package (`pubspec.lock`), printed as `Xxx`, sorted, one per line.
`kinds.txt` is the committed output. `analyzer` is a dev-time dependency used only here.

```sh
cd grammar/dart
dart pub get
dart run bin/list_kinds.dart > kinds.txt
```

`AstVisitor` is declared in a `part` file of `package:analyzer/src/dart/ast/ast.dart`;
the lister follows imports, exports and parts from `lib/dart/ast/visitor.dart` to find it.
The analyzer version is not the SDK version; a bump of either changes `kinds.txt`.

## operators.txt

The same run (`dart run bin/list_kinds.dart`, from `grammar/dart`) also writes `operators.txt`:
one line `<Kind> <lexeme>` per operator of `BinaryExpression`, `PrefixExpression`,
`PostfixExpression` and `AssignmentExpression`, sorted. `bin/operators.dart` makes it:

1. It takes every `static const` of the analyzer's `TokenType` (found with `dart:mirrors`, so the
   lister needs the JIT, as `dart run` is; `TokenType.all` is not used, it leaves out `>>>` and `>>>=`)
   that is not a keyword and whose lexeme has no letter or digit.
2. For each token type and each of the four kinds it parses a one-line program (`var v = a + b;`,
   `var v = -a;`, `var v = a!;`, `var v = a += b;`) with the analyzer's own parser, and keeps the
   line when there is no error and the node is of that kind with that token type as its operator.
3. A binary operator must also have a precedence from `??` to `*`: `parseString` accepts `a ~ b`,
   which is rejected only later ("`~` isn't a binary operator").

The flags of `TokenType` (`isBinaryOperator`, `isUnaryPostfixOperator`, ...) are not used as the
classification: `!=` is not flagged binary, and the postfix `!` has prefix precedence. The parser
is the classification that decides what a fixture can contain. `as` and `is` are keywords and have
their own kinds (`AsExpression`, `IsExpression`); `..`, `?.` and `[]` are not listed either.
