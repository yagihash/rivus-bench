import '../../../harness/rt/dart/rt.dart';

int m2() {
  final $a = p('fixture.dart:3:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// `A();` has the empty body `;`: the field initializer is all that runs.
class A {
  int a = m2();

  A();
}

void fixture() {
  final $a = p('fixture.dart:16:6 fixture'); try {
  t(1);
  final a = A();
  if (d()) {
    t(3 + a.a);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
