import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  var i = 0;
  outer:
  while (i < 2) {
    i++;
    t(2);
    for (var j = 0; j < 2; j++) {
      t(3);
      if (d()) {
        continue outer;
      }
      t(4);
    }
    t(5);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
