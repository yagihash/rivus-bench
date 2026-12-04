import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  final v = d() ? 3 : 0;
  switch (v) {
    case >= 0 when d():
      t(2);
    default:
      t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
