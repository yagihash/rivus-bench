import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Two variables and two updates; the loop ends when they meet or d() is false.
  for (var i = 0, j = 4; i < j - 2 && d(); i++, j--) {
    t(2);
  }
  t(9);
}
