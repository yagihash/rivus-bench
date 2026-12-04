import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ! (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  // A null operand throws, and nothing catches it: the run ends with a throw.
  final a = d() ? 5 : null;
  final b = a!;
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
