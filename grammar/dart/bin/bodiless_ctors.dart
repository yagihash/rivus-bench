// Lists the constructors of the Dart fixtures that have no body, so that no probe can stand in them and
// no call to them is in truth/dart/*.calls.jsonl (docs/SPEC.md §2.2). It reads
// fixtures/dart/*/fixture.dart with the pinned `analyzer` (a static read of the source, nothing is run) and
// prints a JSON array on stdout, sorted. Run from grammar/dart: `dart run bin/bodiless_ctors.dart ../../fixtures/dart`.
//
// With `--calls` it prints instead the calls to these constructors, as rows of the calls truth (docs/SPEC.md §2.2,
// "derived": "static"; the harness adds that field). They are derived from the same static read, without types:
// a name is a constructor when the file declares a type of that name with such a constructor. `--all` (a check
// of this derivation, not used by the harness) takes every generative constructor as a target, with a body or not,
// so that its rows can be compared with the calls the probes observed.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/source/line_info.dart';

bool all = false;

void main(List<String> argv) {
  final args = argv.where((a) => !a.startsWith('--')).toList();
  final calls = argv.contains('--calls') || argv.contains('--all');
  all = argv.contains('--all');
  if (args.length != 1) {
    stderr.writeln('usage: bodiless_ctors.dart [--calls] <fixtures/dart>');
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
  final derived = <Map<String, Object>>[];
  for (final id in ids) {
    final file = File('${root.path}/$id/fixture.dart');
    if (!file.existsSync()) continue;
    final first = out.length;
    // fixture.dart and the files it names in `part` directives (a generated `fixture.g.dart`): the types and the constructors are those
    // of all of them, and a site names its file.
    final srcs = <_Src>[_Src.read('fixture.dart', file)];
    for (final d
        in srcs.first.parsed.unit.directives.whereType<PartDirective>()) {
      final uri = d.uri.stringValue;
      if (uri == null || uri.contains('/') || uri.contains('..')) {
        stderr.writeln(
          '$id: the part URI ${uri == null ? '(not a string)' : "'$uri'"} is not a file name of the fixture directory',
        );
        exit(1);
      }
      final part = File('${root.path}/$id/$uri');
      if (!part.existsSync()) {
        stderr.writeln('$id: the part file $uri does not exist');
        exit(1);
      }
      srcs.add(_Src.read(uri, part));
    }
    // The classes of the fixture ('' is the unnamed one), for the forwarding constructors of a mixin application: it has one for each
    // generative constructor of its superclass.
    final decls = <String, Declaration>{
      for (final f in srcs)
        for (final d in f.parsed.unit.declarations)
          if (d is ClassDeclaration)
            d.namePart.typeName.lexeme: d
          else if (d is ClassTypeAlias)
            d.name.lexeme: d,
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
          if (m is! ConstructorDeclaration || m.factoryKeyword != null)
            continue;
          final n = m.name?.lexeme;
          names.add(n == null || n == 'new' ? '' : n);
        }
      }
      return names.isEmpty ? const [''] : (names..sort());
    }

    for (final f in srcs) {
      final source = f.source;
      final parsed = f.parsed;
      final lines = parsed.lineInfo;
      void add(Token at, String type, String name, String kind) {
        final loc = lines.getLocation(at.offset);
        out.add({
          if (f.name != 'fixture.dart') 'file': f.name,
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
          if (m.factoryKeyword != null || m.redirectedConstructor != null)
            continue;
          if (m.body is! EmptyFunctionBody && !all) continue;
          if (m.initializers.any(
            (i) => i is RedirectingConstructorInvocation,
          )) {
            continue;
          }
          final after = m.name;
          final at = after ?? m.typeName2 ?? m.typeName!.token;
          final name = after == null || after.lexeme == 'new'
              ? (after == null ? type : '$type.new')
              : '$type.${after.lexeme}';
          add(
            at,
            type,
            name,
            m.initializers.isEmpty ? 'bodiless' : 'initializer-list',
          );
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

      for (final d in parsed.unit.declarations) {
        if (d is ClassTypeAlias) {
          // `class C = B with M;`: its implicit forwarding constructors have no body.
          final type = d.name.lexeme;
          for (final n in generative(d.superclass.name.lexeme)) {
            add(
              d.name,
              type,
              n.isEmpty ? type : '$type.$n',
              'mixin-application',
            );
          }
        } else if (d is ClassDeclaration) {
          final part = d.namePart;
          if (part is PrimaryConstructorDeclaration) {
            primary(part);
            final body = d.body;
            if (body is BlockClassBody)
              members(part.typeName.lexeme, body.members);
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
    if (calls) {
      for (final f in srcs) {
        derive(id, f, srcs, out.sublist(first), generative, derived);
      }
    }
  }
  if (calls) {
    derived.sort((a, b) {
      for (final k in const ['fixture', 'site', 'callee']) {
        final c = (a[k] as String).compareTo(b[k] as String);
        if (c != 0) return c;
      }
      return 0;
    });
    print(
      const JsonEncoder.withIndent(null)
          .convert(derived)
          .replaceAll('},{', '},\n{')
          .replaceFirst('[', '[\n')
          .replaceFirst(RegExp(r'\]$'), '\n]'),
    );
    return;
  }
  out.sort((a, b) {
    for (final k in const ['fixture', 'line', 'col', 'name']) {
      final c = (a[k] as Comparable).compareTo(b[k]);
      if (c != 0) return c;
    }
    return 0;
  });
  stdout.write(
    const JsonEncoder.withIndent(null)
        .convert(out)
        .replaceAll('},{', '},\n{')
        .replaceFirst('[', '[\n')
        .replaceFirst(RegExp(r'\]$'), '\n]\n'),
  );
}

/// A source file of a fixture: its name below the fixture's directory, its text and its syntax tree.
class _Src {
  _Src(this.name, this.source, this.parsed);
  factory _Src.read(String name, File file) {
    final source = file.readAsStringSync();
    return _Src(
      name,
      source,
      parseString(
        content: source,
        featureSet: FeatureSet.latestLanguageVersion(),
        throwIfDiagnostics: false,
      ),
    );
  }
  final String name, source;
  final ParseStringResult parsed;
}

// The part of a fixture after this line is the value-flow variants: functions the run never calls.
const flowMarker = '// --- value-flow variants';

/// Rows of the calls truth for the calls in the template part of fixture [id] to the constructors [ctors] (the list
/// above): a creation expression (`Box()`, `new Box.named()`, `const Cst(1)`, `.new(1)`, an enum constant), `super(...)`
/// and `this(...)` of an initializer list, and the implicit `super()` of a generative constructor, of a class that
/// declares none and of a mixin application. The site of a creation is the position the VM reports for a probed
/// constructor (checked with `--all`): the type name after `new`, `const` or type arguments, else the name after the dot
/// of a named constructor, else the type name; a dot shorthand has the period. A tear-off is no call at its own site:
/// it is reported on stderr and gets no row.
void derive(
  String id,
  _Src file,
  List<_Src> files,
  List<Map<String, Object>> ctors,
  List<String> Function(String, [int]) generative,
  List<Map<String, Object>> rows,
) {
  final source = file.source;
  final unit = file.parsed.unit;
  final lines = file.parsed.lineInfo;
  String key(String type, String name) => '$type|${name == 'new' ? '' : name}';
  final target = <String, String>{
    for (final c in ctors)
      key(
        c['type'] as String,
        c['name'] == c['type']
            ? ''
            : (c['name'] as String).substring((c['type'] as String).length + 1),
      ): '${c['file'] ?? 'fixture.dart'}:${c['line']}:${c['col']} ${c['name']}',
  };
  final types = {for (final c in ctors) c['type'] as String};
  final idx = source.indexOf(flowMarker);
  final flowLine = idx < 0 ? 1 << 30 : lines.getLocation(idx).lineNumber;

  // The redirecting factories: `factory Dot.big(int n) = Dot.named;`.
  final redirects = <String, (String, String)>{};
  for (final d in files.expand((f) => f.parsed.unit.declarations)) {
    final body = d is ClassDeclaration ? d.body : null;
    if (d is! ClassDeclaration || body is! BlockClassBody) continue;
    for (final m in body.members) {
      final r = m is ConstructorDeclaration ? m.redirectedConstructor : null;
      if (m is! ConstructorDeclaration || r == null || m.factoryKeyword == null)
        continue;
      redirects[key(d.namePart.typeName.lexeme, m.name?.lexeme ?? '')] = ctorOf(
        r,
      );
    }
  }

  void add(String? callee, Token at, {bool implicit = false, String? kind}) {
    if (callee == null) return;
    final loc = lines.getLocation(at.offset);
    if (loc.lineNumber >= flowLine) return;
    final site = '${file.name}:${loc.lineNumber}:${loc.columnNumber}';
    rows.add({
      'callee': callee,
      'fixture': id,
      'implicit': implicit,
      if (kind != null) 'kind': kind,
      'site': site,
      if (kind == 'super-ctor') 'stmt': site,
    });
  }

  // A creation: the callee is the constructor, or the one a chain of redirecting factories ends in.
  void create(String type, String name, Token at) {
    var t = type, c = name == 'new' ? '' : name;
    var via = false;
    for (var i = 0; redirects.containsKey('$t|$c') && i < 32; i++) {
      (t, c) = redirects['$t|$c']!;
      c = c == 'new' ? '' : c;
      via = true;
    }
    add(target['$t|$c'], at, implicit: via, kind: via ? 'redirect-ctor' : null);
  }

  // The match is by name, with no types: a call `B()` is a creation when the fixture declares a type B. A function, method, variable
  // or parameter of the same name would be read as a creation too, so that is an error here (a fixture must not shadow a type).
  final shadows = _Shadows();
  unit.accept(shadows);
  final shadowed = types.intersection(shadows.names);
  if (shadowed.isNotEmpty) {
    throw StateError(
      '$id: ${shadowed.join(', ')} is a type and also a function, method, variable or parameter: a call by that name is not told apart from a creation',
    );
  }

  unit.accept(_Creations(types, target.keys, create, lines, id, flowLine));

  // `this(...)` and `super(...)` of an initializer list, and the implicit `super()`.
  void ctorCalls(
    String type,
    String? superName,
    Iterable<ClassMember> members,
  ) {
    for (final m in members) {
      if (m is! ConstructorDeclaration || m.factoryKeyword != null) continue;
      final at = m.name ?? m.typeName2 ?? m.typeName!.token;
      var explicit = false;
      for (final i in m.initializers) {
        if (i is RedirectingConstructorInvocation) {
          explicit = true;
          final n = i.constructorSelector?.name2;
          add(target[key(type, n?.lexeme ?? '')], n ?? i.thisKeyword);
        } else if (i is SuperConstructorInvocation) {
          explicit = true;
          final n = i.constructorSelector?.name2;
          add(
            target[key(superName ?? '', n?.lexeme ?? '')],
            n ?? i.superKeyword,
          );
        }
      }
      if (!explicit && superName != null)
        add(target[key(superName, '')], at, implicit: true, kind: 'super-ctor');
    }
  }

  for (final d in unit.declarations) {
    if (d is ClassDeclaration) {
      final part = d.namePart;
      final body = d.body;
      final superName = d.extendsClause?.superclass.name.lexeme;
      if (part is PrimaryConstructorDeclaration || body is! BlockClassBody)
        continue;
      ctorCalls(part.typeName.lexeme, superName, body.members);
      if (!body.members.any((m) => m is ConstructorDeclaration) &&
          superName != null) {
        add(
          target[key(superName, '')],
          part.typeName,
          implicit: true,
          kind: 'super-ctor',
        );
      }
    } else if (d is ClassTypeAlias) {
      // The forwarding constructors: one for each generative constructor of the superclass.
      final sup = d.superclass.name.lexeme;
      for (final n in generative(sup)) {
        add(target[key(sup, n)], d.name, implicit: true, kind: 'super-ctor');
      }
    } else if (d is EnumDeclaration) {
      final type = d.namePart.typeName.lexeme;
      for (final c in d.body.constants) {
        final n = c.arguments?.constructorSelector?.name2;
        add(target[key(type, n?.lexeme ?? '')], n ?? c.name);
      }
      ctorCalls(type, null, d.body.members);
    } else if (d is ExtensionTypeDeclaration) {
      final eb = d.body;
      if (eb is BlockClassBody)
        ctorCalls(d.namePart.typeName.lexeme, null, eb.members);
    }
  }
}

// The type and the constructor name of `Dot._` or `Dot.named` written after `new` or `=`: with no types to tell it
// from an import prefix, the parser reads `Dot` as a prefix; it is the type when it is not followed by a name.
(String, String) ctorOf(ConstructorName c) {
  final t = c.type;
  if (c.name == null && t.importPrefix != null)
    return (t.importPrefix!.name.lexeme, t.name.lexeme);
  return (t.name.lexeme, c.name?.name ?? '');
}

/// The names that the unit declares as a function, method, variable or parameter.
class _Shadows extends RecursiveAstVisitor<void> {
  final names = <String>{};

  @override
  void visitFunctionDeclaration(FunctionDeclaration n) {
    names.add(n.name.lexeme);
    super.visitFunctionDeclaration(n);
  }

  @override
  void visitMethodDeclaration(MethodDeclaration n) {
    names.add(n.name.lexeme);
    super.visitMethodDeclaration(n);
  }

  @override
  void visitVariableDeclaration(VariableDeclaration n) {
    names.add(n.name.lexeme);
    super.visitVariableDeclaration(n);
  }

  @override
  void visitRegularFormalParameter(RegularFormalParameter n) {
    final name = n.name;
    if (name != null) names.add(name.lexeme);
    super.visitRegularFormalParameter(n);
  }

  // `catch (B)`, `for (var B in xs)` and the variables of a pattern also make a name that a call may then refer to.
  @override
  void visitCatchClauseParameter(CatchClauseParameter n) {
    names.add(n.name.lexeme);
    super.visitCatchClauseParameter(n);
  }

  @override
  void visitDeclaredIdentifier(DeclaredIdentifier n) {
    names.add(n.name.lexeme);
    super.visitDeclaredIdentifier(n);
  }

  @override
  void visitDeclaredVariablePattern(DeclaredVariablePattern n) {
    names.add(n.name.lexeme);
    super.visitDeclaredVariablePattern(n);
  }
}

class _Creations extends RecursiveAstVisitor<void> {
  _Creations(
    this.types,
    this.keys,
    this.create,
    this.lines,
    this.id,
    this.flowLine,
  );
  final Set<String> types;
  final Iterable<String> keys;
  final void Function(String, String, Token) create;
  final LineInfo lines;
  final String id;
  final int flowLine;

  @override
  void visitInstanceCreationExpression(InstanceCreationExpression n) {
    final c = n.constructorName;
    final t = c.type;
    final (type, name) = ctorOf(c);
    final bare =
        n.keyword == null && t.typeArguments == null && name.isNotEmpty;
    final at = name.isNotEmpty && t.importPrefix != null
        ? t.name
        : c.name?.token;
    create(type, name, bare ? at! : (t.importPrefix?.name ?? t.name));
    super.visitInstanceCreationExpression(n);
  }

  @override
  void visitMethodInvocation(MethodInvocation n) {
    final t = n.target;
    if (t == null && types.contains(n.methodName.name)) {
      create(n.methodName.name, '', n.methodName.token);
    } else if (t is SimpleIdentifier && types.contains(t.name)) {
      create(t.name, n.methodName.name, n.methodName.token);
    }
    super.visitMethodInvocation(n);
  }

  // A dot shorthand is a constructor of the context type, which is read from a typed variable or a declared return type.
  void shorthand(AstNode n, String name, Token period) {
    if (lines.getLocation(n.offset).lineNumber >= flowLine) return;
    var p = n.parent;
    TypeAnnotation? ctx;
    if (p is VariableDeclaration && p.parent is VariableDeclarationList) {
      ctx = (p.parent as VariableDeclarationList).type;
    } else {
      for (; p != null; p = p.parent) {
        if (p is FunctionDeclaration) ctx = p.returnType;
        if (p is MethodDeclaration) ctx = p.returnType;
        if (p is FunctionDeclaration || p is MethodDeclaration) break;
      }
    }
    if (ctx is NamedType) {
      create(ctx.name.lexeme, name, period);
    } else if (keys.any((k) => k.endsWith('|$name'))) {
      throw StateError(
        '$id: the type of the dot shorthand .$name at ${lines.getLocation(n.offset)} is not a declared type',
      );
    }
  }

  @override
  void visitDotShorthandInvocation(DotShorthandInvocation n) {
    shorthand(n, n.memberName.name, n.period);
    super.visitDotShorthandInvocation(n);
  }

  @override
  void visitDotShorthandConstructorInvocation(
    DotShorthandConstructorInvocation n,
  ) {
    shorthand(n, n.constructorName.name, n.period);
    super.visitDotShorthandConstructorInvocation(n);
  }

  @override
  void visitConstructorReference(ConstructorReference n) {
    if (types.contains(n.constructorName.type.name.lexeme) &&
        lines.getLocation(n.offset).lineNumber < flowLine) {
      stderr.writeln(
        '$id: tear-off ${n.constructorName} at ${lines.getLocation(n.offset)}: no row',
      );
    }
    super.visitConstructorReference(n);
  }
}
