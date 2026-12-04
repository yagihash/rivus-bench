import '../../../harness/rt/dart/rt.dart';

int m2() {
  p('fixture.dart:3:5 m2');
  t(2);
  return 2;
}

// `A();` has the empty body `;`: the field initializer is all that runs.
class A {
  int a = m2();

  A();
}

void fixture() {
  p('fixture.dart:16:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    t(3 + a.a);
  }
  t(9);
}
