import '../../../harness/rt/dart/rt.dart';

class Counter {
  int n = 0;

  int bump(int by) {
    p('fixture.dart:6:7 Counter.bump');
    n += by;
    t(2);
    return n;
  }

  void reset() {
    p('fixture.dart:13:8 Counter.reset');
    n = 0;
    t(3);
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var c = Counter();
  c.bump(1);
  if (d()) {
    c.reset();
  }
  var r = c.bump(2);
  t(9);
}
