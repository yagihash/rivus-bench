import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } catch (e) {
    t(4);
    if (d()) {
      throw 2;
    }
    t(5);
  } finally {
    t(6);
  }
  t(9);
}
