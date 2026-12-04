import '../../../harness/rt/dart/rt.dart';

// A class without a body: it has no members, only the default constructor.
class E;

class H {
  int m() {
    p('fixture.dart:7:7 H.m');
    t(2);
    return 1;
  }
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  final e = E();
  if (d()) {
    t(4);
  }
  final h = H();
  if (d()) {
    h.m();
  }
  t(9);
}
