import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var n = 0; n < 2 && d(); n++) {
    t(2);
  }
  t(9);
}
