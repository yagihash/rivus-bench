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
