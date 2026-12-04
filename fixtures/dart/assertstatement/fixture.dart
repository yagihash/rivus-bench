import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // With asserts off the condition is not evaluated at all, so d() is not called.
  assert(d());
  t(2);
  try {
    assert(d(), 'message');
    t(3);
  } catch (e) {
    t(4);
  }
  t(9);
}
