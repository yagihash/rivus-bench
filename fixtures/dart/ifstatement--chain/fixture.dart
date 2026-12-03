import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  if (d()) {
    t(2);
  } else if (d()) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}
