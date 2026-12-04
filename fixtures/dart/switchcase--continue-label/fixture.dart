import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // The case that continue jumps to carries a label.
  var k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      if (d()) {
        t(3);
        continue second;
      }
      break;
    second:
    case 2:
      t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
