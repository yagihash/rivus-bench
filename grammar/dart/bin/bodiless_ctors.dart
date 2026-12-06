// Lists the constructors of the Dart fixtures that have no body, so that no probe can stand in them and
// no call to them is in truth/dart/*.calls.jsonl (DESIGN.md §3, "Constructors without a body"). It reads
// fixtures/dart/*/fixture.dart with the pinned `analyzer` (a static read of the source, nothing is run) and
// prints a JSON array on stdout, sorted. Run from grammar/dart: `dart run bin/bodiless_ctors.dart ../../fixtures/dart`.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';

void main(List<String> args) {
  if (args.length != 1) {
    stderr.writeln('usage: bodiless_ctors.dart <fixtures/dart>');
    exit(2);
  }
  final root = Directory(args[0]);
  final ids =
      root
          .listSync()
          .whereType<Directory>()
          .map((d) => d.uri.pathSegments.where((s) => s.isNotEmpty).last)
          .where((n) => !n.startsWith('.'))
          .toList()
        ..sort();
  final out = <Map<String, Object>>[];
  for (final id in ids) {
    final file = File('${root.path}/$id/fixture.dart');
    if (!file.existsSync()) continue;
    final parsed = parseString(
      content: file.readAsStringSync(),
      featureSet: FeatureSet.latestLanguageVersion(),
      throwIfDiagnostics: false,
    );
    final lines = parsed.lineInfo;
    void add(Token at, String type, String name, String kind) {
      final loc = lines.getLocation(at.offset);
      out.add({
        'col': loc.columnNumber,
        'fixture': id,
        'kind': kind,
        'line': loc.lineNumber,
        'name': name,
        'type': type,
      });
    }

    void members(String type, Iterable<ClassMember> list) {
      for (final m in list) {
        if (m is! ConstructorDeclaration) continue;
        if (m.factoryKeyword != null || m.redirectedConstructor != null) continue;
        if (m.body is! EmptyFunctionBody) continue;
        if (m.initializers.any((i) => i is RedirectingConstructorInvocation)) {
          continue;
        }
        final after = m.name;
        final at = after ?? m.typeName2 ?? m.typeName!.token;
        final name = after == null || after.lexeme == 'new'
            ? (after == null ? type : '$type.new')
            : '$type.${after.lexeme}';
        add(at, type, name, m.initializers.isEmpty ? 'bodiless' : 'initializer-list');
      }
    }

    // A primary constructor (`class P(final int x)`): bodiless unless a `this` member has a real body.
    void primary(PrimaryConstructorDeclaration p) {
      final type = p.typeName.lexeme;
      final b = p.body;
      if (b != null && b.body is! EmptyFunctionBody) return;
      final after = p.constructorName?.name;
      final hasInit = b != null && b.initializers.isNotEmpty;
      add(
        after ?? p.typeName,
        type,
        after == null || after.lexeme == 'new'
            ? (after == null ? type : '$type.new')
            : '$type.${after.lexeme}',
        hasInit ? 'primary-initializer-list' : 'primary',
      );
    }

    // The names of the generative constructors of a class of this file ('' is the unnamed one), for the
    // forwarding constructors of a mixin application: it has one for each generative constructor of its superclass.
    final decls = <String, Declaration>{
      for (final d in parsed.unit.declarations)
        if (d is ClassDeclaration) d.namePart.typeName.lexeme: d
        else if (d is ClassTypeAlias) d.name.lexeme: d,
    };
    List<String> generative(String type, [int depth = 0]) {
      final d = decls[type];
      if (d is ClassTypeAlias && depth < 32) {
        return generative(d.superclass.name.lexeme, depth + 1);
      }
      if (d is! ClassDeclaration) return const [''];
      final names = <String>[];
      final part = d.namePart;
      if (part is PrimaryConstructorDeclaration) {
        final n = part.constructorName?.name.lexeme;
        names.add(n == null || n == 'new' ? '' : n);
      }
      final body = d.body;
      if (body is BlockClassBody) {
        for (final m in body.members) {
          if (m is! ConstructorDeclaration || m.factoryKeyword != null) continue;
          final n = m.name?.lexeme;
          names.add(n == null || n == 'new' ? '' : n);
        }
      }
      return names.isEmpty ? const [''] : (names..sort());
    }

    for (final d in parsed.unit.declarations) {
      if (d is ClassTypeAlias) {
        // `class C = B with M;`: its implicit forwarding constructors have no body.
        final type = d.name.lexeme;
        for (final n in generative(d.superclass.name.lexeme)) {
          add(d.name, type, n.isEmpty ? type : '$type.$n', 'mixin-application');
        }
      } else if (d is ClassDeclaration) {
        final part = d.namePart;
        if (part is PrimaryConstructorDeclaration) {
          primary(part);
          final body = d.body;
          if (body is BlockClassBody) members(part.typeName.lexeme, body.members);
          continue;
        }
        final type = part.typeName.lexeme;
        final body = d.body;
        if (body is BlockClassBody &&
            !body.members.any((m) => m is ConstructorDeclaration)) {
          add(part.typeName, type, type, 'implicit-default');
        }
        if (body is BlockClassBody) members(type, body.members);
      } else if (d is EnumDeclaration) {
        final np = d.namePart;
        if (np is PrimaryConstructorDeclaration) primary(np);
        members(d.namePart.typeName.lexeme, d.body.members);
      } else if (d is ExtensionTypeDeclaration) {
        final type = d.namePart.typeName.lexeme;
        final cn = d.primaryConstructor.constructorName;
        final after = cn?.name;
        add(
          after ?? d.namePart.typeName,
          type,
          after == null ? type : '$type.${after.lexeme}',
          'extension-type-representation',
        );
        final eb = d.body;
        if (eb is BlockClassBody) members(type, eb.members);
      }
    }
  }
  out.sort((a, b) {
    for (final k in const ['fixture', 'line', 'col', 'name']) {
      final c = (a[k] as Comparable).compareTo(b[k]);
      if (c != 0) return c;
    }
    return 0;
  });
  stdout.write(const JsonEncoder.withIndent(null).convert(out).replaceAll('},{', '},\n{').replaceFirst('[', '[\n').replaceFirst(RegExp(r'\]$'), '\n]\n'));
}
