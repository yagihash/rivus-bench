import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  if (d()) {
    t(2);
  }
  t(9);
}
