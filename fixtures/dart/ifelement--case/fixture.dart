import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // A case pattern with a guard; the else element is taken when either fails.
  final v = d() ? 3 : 0;
  final l = [
    m2(),
    if (v case > 0 when d())
      m3()
    else
      m4(),
    m5(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:22:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:28:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:34:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:40:5 m5');
  t(5);
  return 5;
}

int m6() {
  p('fixture.dart:46:5 m6');
  t(6);
  return 6;
}
