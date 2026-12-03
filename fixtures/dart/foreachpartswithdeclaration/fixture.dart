import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final xs = [1, 2];
  for (final x in xs) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
  }
  t(9);
}
