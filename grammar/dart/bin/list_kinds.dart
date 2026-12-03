// Prints the syntax kinds of the pinned `analyzer` package: the `visitXxx`
// methods of `abstract class AstVisitor<R>`, as `Xxx`, sorted, one per line, on
// stdout. It also writes operators.txt (see operators.dart) next to where it runs.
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
