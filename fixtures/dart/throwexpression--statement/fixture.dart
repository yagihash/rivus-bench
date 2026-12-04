import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    throw 1;
  } catch (e) {
    t(3);
  }
  t(9);
}
