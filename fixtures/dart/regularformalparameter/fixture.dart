import '../../../harness/rt/dart/rt.dart';

int sum(int a, int b) {
  final $a = p('fixture.dart:3:5 sum'); try {
  t(2);
  return a + b;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// A parameter without a type, and one with a function type.
int twice(x) {
  final $a = p('fixture.dart:10:5 twice'); try {
  t(3);
  return x * 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

typedef Thunk = int Function();

int run(Thunk f) {
  final $a = p('fixture.dart:18:5 run'); try {
  t(4);
  return f();
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:24:6 fixture'); try {
  t(1);
  var r = sum(1, 2);
  if (d()) {
    r = twice(r);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
