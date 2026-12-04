import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A label on a do-while and one on a for-in, each left by a labeled break.
  first:
  do {
    t(2);
    for (var x in [1, 2]) {
      t(3);
      if (d()) {
        break first;
      }
    }
    t(5);
  } while (false);
  second:
  for (var x in [1, 2]) {
    t(4);
    if (d()) {
      break second;
    }
    t(6);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
