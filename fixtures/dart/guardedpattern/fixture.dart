import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 3 : 0;
  switch (v) {
    case >= 0 when d():
      t(2);
    default:
      t(3);
  }
  t(9);
}
