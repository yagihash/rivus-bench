import '../../../harness/rt/dart/rt.dart';

// The arguments are evaluated in the order written, also when the names are in another order.
int n(int v) {
  final $a = p('fixture.dart:4:5 n'); try {
  t(v);
  return v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int box({int w = 1, int h = 2}) {
  final $a = p('fixture.dart:10:5 box'); try {
  t(5);
  return w * h;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int pair(int a, int b) {
  final $a = p('fixture.dart:16:5 pair'); try {
  t(6);
  return a - b;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  var r = box(
    h: n(2),
    w: n(3),
  );
  if (d()) {
    r = box(w: 4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
