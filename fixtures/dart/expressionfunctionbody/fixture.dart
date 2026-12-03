import '../../../harness/rt/dart/rt.dart';

int twice(int x) => (p('fixture.dart:3:5 twice'), x * 2).$2;

int sign(int x) => (p('fixture.dart:5:5 sign'), x > 0 ? 1 : -1).$2;

class Box {
  int v = 1;

  int plus(int by) => (p('fixture.dart:10:7 Box.plus'), v + by).$2;
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  t(1);
  var a = twice(2);
  if (d()) {
    a = sign(a);
  } else {
    var b = Box();
    a = b.plus(a);
  }
  // A closure with an expression body.
  var f = (int x) => (p('fixture.dart:24:11 func-lit'), x + 1).$2;
  a = f(a);
  t(9);
}
