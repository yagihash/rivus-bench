import '../../../harness/rt/dart/rt.dart';

int twice(int x) => x * 2; // @p 20-25 fixture.dart:3:5 twice

int sign(int x) => x > 0 ? 1 : -1; // @p 19-33 fixture.dart:5:5 sign

class Box {
  int v = 1;

  int plus(int by) => v + by; // @p 22-28 fixture.dart:10:7 Box.plus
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
  var f = (int x) => x + 1; // @p 21-26 fixture.dart:24:11 func-lit
  a = f(a);
  t(9);
}
