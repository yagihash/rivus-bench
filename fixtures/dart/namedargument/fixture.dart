import '../../../harness/rt/dart/rt.dart';

// The arguments are evaluated in the order written, also when the names are in another order.
int n(int v) {
  p('fixture.dart:4:5 n');
  t(v);
  return v;
}

int box({int w = 1, int h = 2}) {
  p('fixture.dart:10:5 box');
  t(5);
  return w * h;
}

int pair(int a, int b) {
  p('fixture.dart:16:5 pair');
  t(6);
  return a - b;
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var r = box(
    h: n(2),
    w: n(3),
  );
  if (d()) {
    r = box(w: 4);
  }
  t(9);
}
