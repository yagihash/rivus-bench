import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The variables exist before the pattern; it assigns them and declares nothing.
  int a = 0;
  int b = 0;
  [a, b] = [d() ? 1 : 2, 5];
  if (a == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
