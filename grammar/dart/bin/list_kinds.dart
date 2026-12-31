// Prints the syntax kinds of the pinned `analyzer` package: the `visitXxx`
// methods of `abstract class AstVisitor<R>`, as `Xxx`, sorted, one per line, on
// stdout. It also writes operators.txt (see operators.dart) next to where it runs.
//
// How the list is made. The AstVisitor class in package:analyzer has one visitXxx method per concrete node
// type. dart:mirrors cannot be used to list them (it is not available in AOT, and the VM's mirrors are not a
// stable base for tooling), so the lister parses lib/dart/ast/visitor.dart of the pinned analyzer (in the pub
// cache after `dart pub get`) with the analyzer's own parseFile and lists the methods of
// `abstract class AstVisitor<R>`. AstVisitor is declared in a `part` file of
// package:analyzer/src/dart/ast/ast.dart; the lister follows imports, exports and parts from
// lib/dart/ast/visitor.dart to find it. kinds.txt is the committed output (sorted, one per line):
//
//   cd grammar/dart && dart pub get && dart run bin/list_kinds.dart > kinds.txt
//
// The dependency. The only way to get the analyzer's kind list is package:analyzer, and it is a dev-time
// dependency used only here (fixtures and the harness need only the SDK). The analyzer version is not the SDK
// version: `dart pub` resolves a version that supports the SDK, and pubspec.lock is committed, so the list
// changes only when someone bumps it; a bump of either changes kinds.txt. A new SDK that adds syntax is
// noticed when the analyzer is bumped, not when the SDK is (renovate groups the SDK and the analyzer in one
// dependency dashboard entry). Alternatives without the dependency were worse: dart analyze / dart format do
// not print the AST; the language specification's grammar is not the toolchain and is third-party text; a hand-written
// list breaks the principle that the toolchain is the source of the kind names.
//
// Splits (the table records each, harness/table): ForStatement / ForElement by ForParts (for(;;), for-in, for
// with patterns), await for; SwitchStatement / SwitchExpression / SwitchPatternCase / old-style case with
// `continue label`; IfStatement / IfElement with `case`; MethodInvocation (function, method, ?., cascade
// section, call() object, implicit .call); PropertyAccess (getter, ?., setter side); AssignmentExpression
// (=, ??=, compound, to property / index / setter); FunctionExpressionInvocation; ConstructorDeclaration
// (generative, factory, redirecting factory, const, initializer-list forms, super parameters);
// MethodDeclaration (method, getter, setter, operator); MixinDeclaration, ExtensionDeclaration,
// ExtensionTypeDeclaration; patterns (one row each: list, map, record, object, relational, cast, null-check,
// null-assert, logical-or / and, constant, variable, wildcard); FunctionBody (sync, async, async*, sync*);
// YieldStatement (yield, yield-star); AwaitExpression (one row: the await suspends until the future
// completes, a failed future throws at the await).
//
// operators.txt. The same run also writes operators.txt: one line `<Kind> <lexeme>` per operator of
// BinaryExpression, PrefixExpression, PostfixExpression and AssignmentExpression, sorted. bin/operators.dart
// makes it: (1) it takes every `static const` of the analyzer's TokenType (found with dart:mirrors, so the
// lister needs the JIT, as `dart run` is; TokenType.all is not used, it leaves out >>> and >>>=) that is not a
// keyword and whose lexeme has no letter or digit; (2) for each token type and each of the four kinds it
// parses a one-line program (`var v = a + b;`, `var v = -a;`, `var v = a!;`, `var v = a += b;`) with the
// analyzer's own parser, and keeps the line when there is no error and the node is of that kind with that
// token type as its operator; (3) a binary operator must also have a precedence from ?? to *: parseString
// accepts `a ~ b`, which is rejected only later ("~ isn't a binary operator"). The flags of TokenType
// (isBinaryOperator, isUnaryPostfixOperator, ...) are not used as the classification: != is not flagged
// binary, and the postfix ! has prefix precedence. The parser is the classification that decides what a
// fixture can contain. `as` and `is` are keywords and have their own kinds (AsExpression, IsExpression);
// .., ?. and [] are not listed either.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';

import 'operators.dart';

const _package = 'analyzer';
const _start = 'package:analyzer/dart/ast/visitor.dart';
const _className = 'AstVisitor';

void main() {
  final roots = _packageRoots();
  final ClassDeclaration cls;
  try {
    cls = _findClass(_start, roots, {});
  } on StateError catch (e) {
    stderr.writeln(e.message);
    exit(1);
  }
  final kinds = <String>{};
  final body = cls.body;
  if (body is! BlockClassBody) {
    stderr.writeln('$_className has no block body');
    exit(1);
  }
  for (final member in body.members) {
    if (member is! MethodDeclaration) continue;
    final name = member.name.lexeme;
    if (name.startsWith('visit')) kinds.add(name.substring('visit'.length));
  }
  stdout.write(([...kinds]..sort()).map((k) => '$k\n').join());
  File('operators.txt').writeAsStringSync(listOperators());
}

/// Package name -> lib directory, from the package config `dart pub get` wrote.
Map<String, Uri> _packageRoots() {
  final file = File('.dart_tool/package_config.json');
  if (!file.existsSync()) {
    throw StateError(
      'run `dart pub get` first (no .dart_tool/package_config.json)',
    );
  }
  final config = jsonDecode(file.readAsStringSync()) as Map<String, dynamic>;
  final base = file.absolute.uri;
  Uri dir(String u) => u.endsWith('/') ? Uri.parse(u) : Uri.parse('$u/');
  return {
    for (final p in config['packages'] as List)
      p['name'] as String: base
          .resolveUri(dir(p['rootUri'] as String))
          .resolveUri(dir(p['packageUri'] as String)),
  };
}

String? _path(String uri, Map<String, Uri> roots) {
  final u = Uri.parse(uri);
  if (u.scheme != 'package' || u.pathSegments.first != _package) return null;
  return roots[_package]!
      .resolve(u.pathSegments.skip(1).join('/'))
      .toFilePath();
}

/// Finds the declaration of [_className], following imports and exports of
/// the `analyzer` package when it is not declared in [uri] itself.
ClassDeclaration _findClass(
  String uri,
  Map<String, Uri> roots,
  Set<String> seen,
) {
  final found = _search(uri, roots, seen);
  if (found == null) throw StateError('$_className not found from $_start');
  return found;
}

ClassDeclaration? _search(
  String uri,
  Map<String, Uri> roots,
  Set<String> seen,
) {
  final path = _path(uri, roots);
  if (path == null || !seen.add(path)) return null;
  final unit = _parse(path);
  final own = _declared(unit, path);
  if (own != null) return own;
  // The class may live in a `part` file of this library.
  for (final d in unit.directives.whereType<PartDirective>()) {
    final target = d.uri.stringValue;
    if (target == null) continue;
    final partPath = File(path).parent.uri.resolve(target).toFilePath();
    final found = _declared(_parse(partPath), partPath);
    if (found != null) return found;
  }
  for (final d in unit.directives) {
    if (d is! NamespaceDirective) continue;
    final target = d.uri.stringValue;
    if (target == null) continue;
    final r = _search(
      target.startsWith('package:')
          ? target
          : Uri.parse(uri).resolve(target).toString(),
      roots,
      seen,
    );
    if (r != null) return r;
  }
  return null;
}

CompilationUnit _parse(String path) => parseFile(
  path: path,
  featureSet: FeatureSet.latestLanguageVersion(),
  throwIfDiagnostics: false,
).unit;

ClassDeclaration? _declared(CompilationUnit unit, String path) {
  for (final d in unit.declarations) {
    if (d is ClassDeclaration && d.namePart.typeName.lexeme == _className) {
      stderr.writeln('$_className declared in $path');
      return d;
    }
  }
  return null;
}
