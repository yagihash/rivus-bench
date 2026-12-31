// Says, for a call site of a Dart fixture, the static type of the receiver and the name of the member, from the AST that the
// pinned `analyzer` resolved (nothing is run). The member has to be declared in the SDK: a fixture's own method is not a
// std call. harness/truth/dartstatic.go asks it for the sites whose receiver its text matching cannot type. It is one
// process for all the sites of a take.
//
// Run from grammar/dart: `dart run bin/receiver_types.dart <dir>`. <dir> holds the sources and their package config; the
// caller writes both. A request is one JSON line on stdin: {"changed": [paths written or removed since the last request],
// "file": path, "offset": UTF-16 offset in the file, "await": bool}. The offset is that of the member's name, or with "await"
// that of the `await` whose operand is the call or the getter. The answer is one JSON line on stdout: {"type": class,
// "name": member, "getter": bool} or {"error": reason}; "type" is empty for a top-level function of the SDK. At the end of stdin <dir> is removed.
import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

Future<void> main(List<String> args) async {
  if (args.length != 1) {
    stderr.writeln('usage: receiver_types.dart <dir>');
    exit(2);
  }
  final context = AnalysisContextCollection(includedPaths: [args[0]])
      .contexts
      .single;
  final lines = stdin.transform(utf8.decoder).transform(const LineSplitter());
  await for (final line in lines) {
    final q = jsonDecode(line) as Map<String, dynamic>;
    for (final path in (q['changed'] as List).cast<String>()) {
      context.changeFile(path);
    }
    await context.applyPendingFileChanges();
    final result = await context.currentSession.getResolvedUnit(
      q['file'] as String,
    );
    Map<String, Object> answer;
    if (result is ResolvedUnitResult) {
      final find = _Find(q['offset'] as int, q['await'] as bool);
      result.unit.accept(find);
      answer = find.answer ?? {'error': 'no method call or getter at the site'};
    } else {
      answer = {'error': 'the file is not resolved: $result'};
    }
    stdout.writeln(jsonEncode(answer));
    await stdout.flush();
  }
  Directory(args[0]).deleteSync(recursive: true);
}

class _Find extends RecursiveAstVisitor<void> {
  _Find(this.offset, this.isAwait);

  final int offset;
  final bool isAwait;
  Map<String, Object>? answer;

  @override
  void visitAwaitExpression(AwaitExpression node) {
    if (isAwait && node.offset == offset) {
      final e = node.expression;
      if (e is MethodInvocation) {
        _member(e.realTarget, e.methodName, getter: false);
      } else if (e is PrefixedIdentifier) {
        _member(e.prefix, e.identifier, getter: true);
      } else if (e is PropertyAccess) {
        _member(e.realTarget, e.propertyName, getter: true);
      }
    }
    super.visitAwaitExpression(node);
  }

  @override
  void visitMethodInvocation(MethodInvocation node) {
    if (!isAwait && node.methodName.offset == offset) {
      _member(node.realTarget, node.methodName, getter: false);
    }
    super.visitMethodInvocation(node);
  }

  // A named constructor (`List.generate(..)`): the class is the one written.
  @override
  void visitInstanceCreationExpression(InstanceCreationExpression node) {
    final name = node.constructorName.name;
    if (!isAwait && name != null && name.offset == offset) {
      final type = node.staticType;
      final member = node.constructorName.element;
      if (type is! InterfaceType || member == null) {
        answer = {'error': 'the constructor is not resolved'};
      } else if (!member.library.isInSdk) {
        answer = {
          'error':
              '${type.element.name}.${name.name} is not declared in the SDK',
        };
      } else {
        answer = {
          'type': type.element.name!,
          'name': name.name,
          'getter': false,
        };
      }
    }
    super.visitInstanceCreationExpression(node);
  }

  void _member(
    Expression? target,
    SimpleIdentifier name, {
    required bool getter,
  }) {
    if (target == null) {
      // A top-level function of the SDK (`jsonDecode`) has no class: its entry is its name alone.
      final function = name.element;
      if (function is TopLevelFunctionElement && function.library.isInSdk) {
        answer = {'type': '', 'name': name.name, 'getter': false};
        return;
      }
      answer = {'error': '${name.name} has no receiver'};
      return;
    }
    // A static member has the class itself as its target, which has no static type.
    final written = target is Identifier ? target.element : null;
    final type = target.staticType;
    final String? cls;
    if (written is InterfaceElement) {
      cls = written.name;
    } else {
      cls = type is InterfaceType ? type.element.name : null;
    }
    if (cls == null) {
      answer = {
        'error':
            'the receiver has no class as its static type: ${type?.getDisplayString() ?? 'none'}',
      };
    } else if (name.element == null ||
        (getter && name.element is! GetterElement)) {
      answer = {
        'error': '$cls has no ${getter ? 'getter' : 'member'} ${name.name}',
      };
    } else if (!(name.element!.library?.isInSdk ?? false)) {
      // The member's library, not the receiver's class: a member that a fixture class inherits from the SDK is one of the SDK.
      answer = {'error': '$cls.${name.name} is not declared in the SDK'};
    } else {
      answer = {'type': cls, 'name': name.name, 'getter': getter};
    }
  }
}
