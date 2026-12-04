import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final l = [for (var (i, j) = (0, 3); i < j && d(); i++, j--)
        m2() + i,
    m3(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:16:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:22:5 m3');
  t(3);
  return 3;
}
