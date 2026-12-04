import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Acc {
  int c = m2();
  final int a;
  final int b;

  Acc(int v)
      : a = m3(),
        assert(v >= 0),
        b = d()
            ? m4()
            : m5() {
    p('fixture.dart:11:3 Acc');
    t(6);
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var o = Acc(1);
  t(9);
}

int m2() {
  p('fixture.dart:29:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:35:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:41:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:47:5 m5');
  t(5);
  return 5;
}
