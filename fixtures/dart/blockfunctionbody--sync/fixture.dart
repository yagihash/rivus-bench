import '../../../harness/rt/dart/rt.dart';

// A block body without a modifier runs synchronously: it returns early or falls through.
int pick(int x) {
  p('fixture.dart:4:5 pick');
  if (d()) {
    t(2);
    return x;
  }
  t(3);
  return -x;
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  var r = pick(1);
  t(9);
}
