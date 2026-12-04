import '../../../harness/rt/dart/rt.dart';

class A {
  int m() {
    final $a = p('fixture.dart:4:7 A.m'); try {
    t(2);
    return 1;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:11:6 fixture'); try {
  t(1);
  final a = A();
  if (d()) {
    a.m();
  }
  a.m();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
