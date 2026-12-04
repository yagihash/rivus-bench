import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  var n = 0;
  again:
  while (n < 2) {
    n++;
    t(2);
    if (d()) {
      continue again;
    }
    t(3);
    if (d()) {
      break again;
    }
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
