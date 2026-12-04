import '../../../harness/rt/dart/rt.dart';

// A function type is reified: a function is an Op only if its type matches the alias.
typedef Op = int Function(int);

int inc(int x) {
  p('fixture.dart:6:5 inc');
  t(2);
  return x + 1;
}

String name(String s) {
  p('fixture.dart:12:8 name');
  t(3);
  return s;
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  Object o = name;
  if (d()) {
    o = inc;
  }
  if (o is Op) {
    final Op f = o;
    t(4 + f(1));
  } else {
    t(4);
  }
  t(9);
}
