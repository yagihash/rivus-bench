import '../../../harness/rt/dart/rt.dart';

// A function type is reified: a function is an Op only if its type matches the alias.
typedef Op = int Function(int);

int inc(int x) {
  final $a = p('fixture.dart:6:5 inc'); try {
  t(2);
  return x + 1;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

String name(String s) {
  final $a = p('fixture.dart:12:8 name'); try {
  t(3);
  return s;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:18:6 fixture'); try {
  t(1);
  Object o = name;
  if (d()) {
    o = inc;
  }
  if (o is Op) {
    final Op f = o;
    t(4 + f(1));
  } else {
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
