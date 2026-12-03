import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // throw is an expression: it can stand in an operand and never produces a value.
  try {
    final a = d() ? 1 : null;
    final b = a ?? (throw 2);
    t(b);
  } catch (e) {
    t(8);
  }
  t(9);
}
