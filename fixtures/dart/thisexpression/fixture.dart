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
    this.w = 3;
    return this.other() + w;
  }

  int other() {
    p('fixture.dart:40:7 Sub.other');
    t(7);
    return this.w;
  }

  Sub self() {
    p('fixture.dart:46:7 Sub.self');
    t(8);
    return this;
  }
}

void fixture() {
  p('fixture.dart:53:6 fixture');
  t(1);
  final s = Sub();
  if (d()) {
    s.m();
  }
  final r = s.self();
  r.other();
  t(9);
}
