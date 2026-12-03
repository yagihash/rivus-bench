// Lists the operators of the pinned `analyzer`: for every `TokenType` the
// scanner knows, the operator forms the analyzer's parser accepts for it.
// The parser alone is not enough: `parseString` reports no error for `a ~ b`
// (the "not a binary operator" check comes later), so a binary operator must
// also have a binary precedence, from `??` (lowest) to `*` (highest).
// One line `<Kind> <lexeme>` per form, sorted. Needs the JIT (`dart run`),
// because the token types are found with `dart:mirrors`.
// ignore: deprecated_member_use
import 'dart:mirrors';

import 'package:analyzer/dart/analysis/features.dart';
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';

/// Source that uses [t] in each form; the parser decides which one is real.
final _forms = <String, String Function(String)>{
  'BinaryExpression': (l) => 'var v = a $l b;',
  'PrefixExpression': (l) => 'var v = $l a;',
  'PostfixExpression': (l) => 'var v = a $l;',
  'AssignmentExpression': (l) => 'var v = a $l b;',
};

String listOperators() {
  final lines = <String>{};
  for (final t in _tokenTypes()) {
    if (t.lexeme.isEmpty || t.lexeme.contains(RegExp(r'[A-Za-z0-9_$]'))) {
      continue;
    }
    for (final e in _forms.entries) {
      if (e.key == 'BinaryExpression' && !_isBinaryPrecedence(t)) continue;
      if (_parsesAs(e.key, e.value(t.lexeme), t)) {
        lines.add('${e.key} ${t.lexeme}');
      }
    }
  }
  return ([...lines]..sort()).map((l) => '$l\n').join();
}

bool _isBinaryPrecedence(TokenType t) =>
    t.precedence >= TokenType.QUESTION_QUESTION.precedence &&
    t.precedence <= TokenType.STAR.precedence;

/// Every `static const` of `TokenType` that is not a keyword.
Set<TokenType> _tokenTypes() {
  final cm = reflectClass(TokenType);
  final out = <TokenType>{};
  cm.staticMembers.forEach((name, m) {
    if (!m.isGetter) return;
    final v = cm.getField(name).reflectee;
    if (v is TokenType && v is! Keyword) out.add(v);
  });
  return out;
}

/// True when [source] parses without error to a [kind] whose operator is [t].
bool _parsesAs(String kind, String source, TokenType t) {
  final r = parseString(
    content: source,
    featureSet: FeatureSet.latestLanguageVersion(),
    throwIfDiagnostics: false,
  );
  if (r.errors.isNotEmpty) return false;
  final decls = r.unit.declarations;
  if (decls.length != 1) return false;
  final decl = decls.single;
  if (decl is! TopLevelVariableDeclaration) return false;
  if (decl.variables.variables.length != 1) return false;
  final e = decl.variables.variables.single.initializer;
  final op = switch (e) {
    BinaryExpression() when kind == 'BinaryExpression' => e.operator,
    PrefixExpression() when kind == 'PrefixExpression' => e.operator,
    PostfixExpression() when kind == 'PostfixExpression' => e.operator,
    AssignmentExpression() when kind == 'AssignmentExpression' => e.operator,
    _ => null,
  };
  return op != null && op.type == t;
}
