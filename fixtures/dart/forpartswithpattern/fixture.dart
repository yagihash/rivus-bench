import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var (i, j) = (0, 3); i < j && d(); i++, j--) {
    t(2);
  }
  t(9);
}
