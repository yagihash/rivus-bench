import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The label of `continue next` names a case of the switch.
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      continue next;
    next:
    case 2:
      t(3);
  }
  t(9);
}
