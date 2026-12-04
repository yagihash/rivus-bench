import '../../../harness/rt/dart/rt.dart';

int arm(int n) {
  final $a = p('fixture.dart:3:5 arm'); try {
  t(n);
  return n;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  final v = d() ? 1 : (d() ? 2 : 3);
  final r = switch (v) {
    1 => arm(2),
    2 => arm(3),
    _ => arm(4),
  };
  t(r + 10);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
