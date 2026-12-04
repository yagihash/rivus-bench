import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // Two variables and two updates; the loop ends when they meet or d() is false.
  for (var i = 0, j = 4; i < j - 2 && d(); i++, j--) {
    t(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
