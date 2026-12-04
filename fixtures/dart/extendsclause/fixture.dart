import '../../../harness/rt/dart/rt.dart';

class Base {
  int v = 1;

  Base() {
    p('fixture.dart:6:3 Base');
    t(2);
  }

  int m() {
    p('fixture.dart:11:7 Base.m');
    t(3);
    return v;
  }

  int get g {
    p('fixture.dart:17:11 Base.g');
    t(4);
    return v;
  }
}

class Sub extends Base {
  int w = 2;

  Sub() {
    p('fixture.dart:27:3 Sub');
    t(5);
  }

  @override
  int m() {
    p('fixture.dart:33:7 Sub.m');
    t(6);
    return v;
  }
}

void fixture() {
  p('fixture.dart:40:6 fixture');
  t(1);
  // Virtual dispatch: the static type is Base, the object decides.
  Base b = Base();
  if (d()) {
    b = Sub();
  }
  b.m();
  t(9);
}
