import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var base = 10;
  // A local function sees the variables around it.
  int plus(int a) {
    p('fixture.dart:8:7 plus');
    t(2);
    return a + base;
  }
  var r = plus(1);
  if (d()) {
    base = 20;
    r = plus(2);
  }
  // A local function can call itself.
  int down(int n) {
    p('fixture.dart:19:7 down');
    if (n > 0) {
      t(3);
      return down(n - 1);
    }
    return 0;
  }
  r = down(2);
  t(9);
}
