import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // `case` with a guard; the else branch runs when the pattern or the guard fails.
  final v = d() ? 3 : 0;
  if (v case > 0 when d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
