import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  final v = d() ? 7 : 2;
  switch (v) {
    case 1 || 2:
      t(2);
    case > 5:
      t(3);
    default:
      t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
