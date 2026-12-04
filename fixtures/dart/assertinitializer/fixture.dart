import '../../../harness/rt/dart/rt.dart';

// With asserts off an assert of the initializer list is skipped: its condition is not
// evaluated, so m4() is never called, between the entries before and after it.
class As {
  final int a;
  final int b;

  As(int v)
      : a = m2(),
        assert(m4() > v, 'message'),
        b = m3() {
    p('fixture.dart:9:3 As');
    t(5);
  }
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  var o = As(1);
  t(9);
}

int m2() {
  p('fixture.dart:25:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:31:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:37:5 m4');
  t(4);
  return 4;
}
