import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // continue in a do-while goes to the condition, not to the top of the body.
  var n = 0;
  do {
    n++;
    t(2);
    if (d()) {
      t(3);
      continue;
    }
    t(4);
  } while (n < 2 && d());
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
