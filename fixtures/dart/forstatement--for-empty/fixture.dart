import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // No init, condition or update: only the break leaves.
  var n = 0;
  for (;;) {
    t(2);
    if (n >= 2 || d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
