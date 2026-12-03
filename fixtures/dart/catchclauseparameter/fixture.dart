import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The second parameter of a catch clause is the stack trace.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } catch (e, s) {
    t(4);
  }
  t(9);
}
