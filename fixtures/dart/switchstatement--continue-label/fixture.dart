import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Trap: continue with a label inside a switch jumps to the labeled case, not to a loop.
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      if (d()) {
        t(3);
        continue next;
      }
      t(4);
    next:
    case 2:
      t(5);
    default:
      t(6);
  }
  t(9);
}
