import '../../../harness/rt/dart/rt.dart';

int inc(int x) {
  final $a = p('fixture.dart:3:5 inc'); try {
  t(2);
  return x + 1;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

T same<T>(T v) {
  final $a = p('fixture.dart:9:3 same'); try {
  t(3);
  return v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

typedef IntFn = int Function(int);

int apply(IntFn f, int v) {
  final $a = p('fixture.dart:17:5 apply'); try {
  var r = f(v);
  return r;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int cmp(int a, int b) {
  final $a = p('fixture.dart:23:5 cmp'); try {
  t(4);
  return a - b;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:29:6 fixture'); try {
  t(1);
  // A tear-off passed on, then called by its holder.
  var r = apply(inc, 1);
  // A tear-off kept in a variable, and a generic one instantiated at the reference.
  var g = inc;
  IntFn h = same<int>;
  if (d()) {
    r = g(2);
  } else {
    r = h(3);
  }
  // A tear-off called from the SDK.
  var xs = [2, 1];
  xs.sort(cmp);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
