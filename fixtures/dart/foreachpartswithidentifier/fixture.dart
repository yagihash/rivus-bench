import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int x = 0;
  for (x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(4 + x);
  t(9);
}
