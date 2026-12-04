import '../../../harness/rt/dart/rt.dart';

int pick(int n) {
  p('fixture.dart:3:5 pick');
  t(n);
  return n;
}

int early() {
  p('fixture.dart:9:5 early');
  if (d()) {
    t(3);
    return 1;
  }
  t(4);
  return 2;
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  final a = d()
      ? pick(2)
      : 3;
  final b = d() ? (d() ? 10 : 20) : 30;
  t(a + b);
  t(9);
}
