import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  var n = 0;
  while (n < 2 && d()) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
