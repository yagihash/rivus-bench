import '../../../harness/rt/dart/rt.dart';

int init() {
  final $a = p('fixture.dart:3:5 init'); try {
  t(2);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// Instance field initializers run, in order, each time an object is made.
class A {
  int a = init();
  int b = 7;
  static int s = init();
  late int l = init();
}

void fixture() {
  final $a = p('fixture.dart:17:6 fixture'); try {
  t(1);
  final a = A();
  if (d()) {
    final x = a.l;
  }
  final b = A();
  t(10 + a.b + A.s);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
