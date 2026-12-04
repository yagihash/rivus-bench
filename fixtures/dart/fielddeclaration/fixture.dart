import '../../../harness/rt/dart/rt.dart';

int init() {
  p('fixture.dart:3:5 init');
  t(2);
  return 5;
}

// Instance field initializers run, in order, each time an object is made.
class A {
  int a = init();
  int b = 7;
  static int s = 3;
  late int l = init();
}

void fixture() {
  p('fixture.dart:17:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    final x = a.l;
  }
  final b = A();
  t(10 + a.b + A.s);
  t(9);
}
