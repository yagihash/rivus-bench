import '../../../harness/rt/dart/rt.dart';

class A {
  int a = 0;

  int m() {
    p('fixture.dart:6:7 A.m');
    t(2);
    return a;
  }
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  t(1);
  final a = A();
  a.a = 4;
  if (d()) {
    a.m();
  }
  t(9);
}
