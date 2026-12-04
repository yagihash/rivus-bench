import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A closure called at once, and one called through a variable.
  (() => (p('fixture.dart:7:4 func-lit'), 1).$2)();
  var f = (int x) {
    p('fixture.dart:8:11 func-lit');
    t(2);
    return x + 1;
  };
  var r = f(1);
  if (d()) {
    r = f(2);
  }
  t(9);
}
