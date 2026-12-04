import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A record pattern declares the two variables of the loop.
  for (var (i, j) = (0, 3); i < j && d(); i++, j--) {
    t(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
