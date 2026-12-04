import '../../../harness/rt/dart/rt.dart';

void none() {
  p('fixture.dart:3:6 none');
  t(2);
}

// Required, optional positional and named parameters.
int mix(int a, [int b = 2]) {
  p('fixture.dart:9:5 mix');
  t(3);
  return a + b;
}

int named(int a, {int c = 3}) {
  p('fixture.dart:15:5 named');
  t(4);
  return a + c;
}

void fixture() {
  p('fixture.dart:21:6 fixture');
  t(1);
  none();
  var r = mix(1);
  if (d()) {
    r = named(1, c: 7);
  }
  t(9);
}
