import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    try {
      t(3);
      if (d()) {
        throw 1;
      }
      t(4);
    } catch (e) {
      t(5);
      if (d()) {
        rethrow;
      }
      t(6);
    }
    t(7);
  } catch (e) {
    t(8);
  }
  t(9);
}
