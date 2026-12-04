import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  Box operator +(Box o) {
    p('fixture.dart:6:7 Box.+');
    t(2);
    return Box().._n = _n + o._n;
  }

  bool operator ==(Object o) => (p('fixture.dart:12:8 Box.=='), o is Box && o._n == _n).$2;
}

void fixture() {
  p('fixture.dart:15:6 fixture');
  t(1);
  final b = Box();
  final c = b + Box();
  if (d()) {
    final e = b == c;
  }
  t(9);
}
