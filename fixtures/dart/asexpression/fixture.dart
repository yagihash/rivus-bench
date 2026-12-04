import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A failed cast throws.
  final Object o = d() ? 1 : 'a';
  try {
    final n = o as int;
    t(2);
  } catch (e) {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
