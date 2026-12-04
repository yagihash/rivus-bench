import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var (a, b) = (d() ? 1 : 2, 5);
  if (a == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
