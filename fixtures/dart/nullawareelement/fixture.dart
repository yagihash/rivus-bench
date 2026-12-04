import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // `?e` adds the value only if it is not null; the operand is evaluated either way.
  final l = [
    m2(),
    ?n3(),
    m4(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:18:5 m2');
  t(2);
  return 2;
}

int m4() {
  p('fixture.dart:24:5 m4');
  t(4);
  return 4;
}

int? n3() {
  p('fixture.dart:30:6 n3');
  t(3);
  return d() ? null : 30;
}
