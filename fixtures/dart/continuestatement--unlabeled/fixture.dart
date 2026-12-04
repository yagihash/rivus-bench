import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
      continue;
    }
    t(4);
  }
  t(9);
}
