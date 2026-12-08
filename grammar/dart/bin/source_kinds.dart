// Prints the syntax kinds (the names of the `visitXxx` methods of kinds.txt) that occur in the Dart files given as
// arguments, sorted, one per line, on stdout. A static read with the pinned `analyzer`; nothing is run.
// Used by `harness check-grammar -set programs` for the `uses.kinds` of a program (docs/G15-PLAN.md §3.2).
// Run from grammar/dart: `dart run bin/source_kinds.dart /abs/a.dart /abs/b.dart`.
import 'dart:io';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';

class _Kinds extends GeneralizingAstVisitor<void> {
  final kinds = <String>{};
  @override
  void visitNode(AstNode node) {
    final n = node.runtimeType.toString();
    kinds.add(n.endsWith('Impl') ? n.substring(0, n.length - 4) : n);
    super.visitNode(node);
  }
}

void main(List<String> files) {
  final v = _Kinds();
  for (final f in files) {
    final r = parseString(
      content: File(f).readAsStringSync(),
      featureSet: FeatureSet.latestLanguageVersion(),
      throwIfDiagnostics: true,
    );
    r.unit.accept(v);
  }
  stdout.write(([...v.kinds]..sort()).map((k) => '$k\n').join());
}
