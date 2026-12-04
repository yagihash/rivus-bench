import '../../../harness/rt/dart/rt.dart';

// The default is used when the argument is left out.
int grow(int a, [int b = 10]) {
  final $a = p('fixture.dart:4:5 grow'); try {
  if (b > 10) {
    t(2);
  } else {
    t(3);
  }
  return a + b;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int scale({int by = 2}) {
  final $a = p('fixture.dart:14:5 scale'); try {
  t(4);
  return by;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:20:6 fixture'); try {
  t(1);
  if (d()) {
    grow(1, 20);
  } else {
    grow(1);
  }
  scale();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
