import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      break;
    default:
      t(3);
  }
  t(9);
}
