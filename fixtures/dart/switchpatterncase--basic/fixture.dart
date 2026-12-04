import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 7 : 2;
  switch (v) {
    case 1 || 2:
      t(2);
    case > 5:
      t(3);
    default:
      t(4);
  }
  t(9);
}
