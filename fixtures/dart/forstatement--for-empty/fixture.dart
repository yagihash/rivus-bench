import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // No init, condition or update: only the break leaves.
  var n = 0;
  for (;;) {
    t(2);
    if (n >= 2 || d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
}
