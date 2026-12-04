import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final r = (
    m2(),
    d() ? 1 : 2,
  );
  if (r.$2 == 1) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}

int m2() {
  p('fixture.dart:20:5 m2');
  t(2);
  return 2;
}
