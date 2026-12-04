import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is  (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  final l = [1, 2];
  final i = d() ? 1 : 0;
  l[i] = 5;
  t(2);
  l[i] += 1;
  t(3);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
