import '../../../harness/rt/dart/rt.dart';

class A {
  int a = 0;

  int m() {
    final $a = p('fixture.dart:6:7 A.m'); try {
    t(2);
    return a;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:13:6 fixture'); try {
  t(1);
  final a = A();
  a.a = 4;
  if (d()) {
    a.m();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
