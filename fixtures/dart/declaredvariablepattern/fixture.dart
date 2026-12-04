import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // `int n` matches only an int, and declares n.
  final Object o = d() ? 1 : 'a';
  if (o case int n) {
    if (n > 0) {
      t(2);
    }
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
