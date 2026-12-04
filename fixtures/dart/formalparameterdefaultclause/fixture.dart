import '../../../harness/rt/dart/rt.dart';

// The default is used when the argument is left out.
int grow(int a, [int b = 10]) {
  p('fixture.dart:4:5 grow');
  if (b > 10) {
    t(2);
  } else {
    t(3);
  }
  return a + b;
}

int scale({int by = 2}) {
  p('fixture.dart:14:5 scale');
  t(4);
  return by;
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  if (d()) {
    grow(1, 20);
  } else {
    grow(1);
  }
  scale();
  t(9);
}
