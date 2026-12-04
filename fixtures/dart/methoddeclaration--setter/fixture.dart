import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  set n(int v) {
    p('fixture.dart:6:7 Box.n');
    t(2);
    _n = v;
  }

  int get n {
    p('fixture.dart:12:11 Box.n');
    t(3);
    return _n;
  }
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  final b = Box();
  b.n = 4;
  if (d()) {
    b.n = 5;
  }
  final x = b.n;
  t(9);
}
