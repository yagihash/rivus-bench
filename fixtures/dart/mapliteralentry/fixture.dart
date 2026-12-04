import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final m = {
    m2():
        m3(),
    if (d())
      m4():
          m5(),
  };
  t(10 + m.length);
  t(9);
}

int m2() {
  p('fixture.dart:19:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:25:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:31:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:37:5 m5');
  t(5);
  return 5;
}
