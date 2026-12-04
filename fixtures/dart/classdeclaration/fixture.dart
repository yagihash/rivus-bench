import '../../../harness/rt/dart/rt.dart';

class A {
  int m() {
    p('fixture.dart:4:7 A.m');
    t(2);
    return 1;
  }
}

void fixture() {
  p('fixture.dart:11:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    a.m();
  }
  a.m();
  t(9);
}
