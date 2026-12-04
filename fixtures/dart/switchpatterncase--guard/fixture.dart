import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The first guard can fail; control then goes to the next case.
  final v = d() ? 7 : 2;
  switch (v) {
    case > 1 when d():
      t(2);
    case > 1:
      t(3);
    default:
      t(4);
  }
  t(9);
}
