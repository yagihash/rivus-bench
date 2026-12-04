import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // throw is an expression: it can stand in an operand and never produces a value.
  try {
    final a = d() ? 5 : null;
    final b = a ?? (throw 2);
    t(b);
  } catch (e) {
    t(8);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
