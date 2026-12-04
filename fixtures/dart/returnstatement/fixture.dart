import '../../../harness/rt/dart/rt.dart';

int pick(int n) {
  final $a = p('fixture.dart:3:5 pick'); try {
  t(n);
  return n;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int early() {
  final $a = p('fixture.dart:9:5 early'); try {
  if (d()) {
    t(3);
    return 1;
  }
  t(4);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:19:6 fixture'); try {
  t(1);
  // return leaves early on one path and at the end on the other.
  final r = early();
  t(r + 10);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
