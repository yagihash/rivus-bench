import '../../../harness/rt/dart/rt.dart';

int sum(int a, int b) {
  p('fixture.dart:3:5 sum');
  t(2);
  return a + b;
}

// A parameter without a type, and one with a function type.
int twice(x) {
  p('fixture.dart:10:5 twice');
  t(3);
  return x * 2;
}

typedef Thunk = int Function();

int run(Thunk f) {
  p('fixture.dart:18:5 run');
  t(4);
  return f();
}

void fixture() {
  p('fixture.dart:24:6 fixture');
  t(1);
  var r = sum(1, 2);
  if (d()) {
    r = twice(r);
  }
  t(9);
}
