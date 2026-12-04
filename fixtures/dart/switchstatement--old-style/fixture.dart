import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Old-style cases: an empty case falls into the next one, the others end with break.
  final k = d() ? 1 : (d() ? 2 : 3);
  switch (k) {
    case 1:
    case 2:
      t(2);
      break;
    case 3:
      t(3);
      break;
    default:
      t(4);
  }
  t(9);
}
