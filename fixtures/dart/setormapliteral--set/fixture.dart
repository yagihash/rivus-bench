import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final s = {
    m2(),
    if (d())
      m3(),
    m4(),
  };
  t(10 + s.length);
  t(9);
}

int m2() {
  p('fixture.dart:18:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:24:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:30:5 m4');
  t(4);
  return 4;
}
