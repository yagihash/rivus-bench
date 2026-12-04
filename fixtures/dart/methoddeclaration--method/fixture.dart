import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  int bump(int by) {
    p('fixture.dart:6:7 Box.bump');
    t(2);
    return _n += by;
  }

  int twice() => _n * 2; // @p 17-23 fixture.dart:12:7 Box.twice

  static int make() {
    p('fixture.dart:14:14 Box.make');
    t(3);
    return 1;
  }
}

void fixture() {
  p('fixture.dart:21:6 fixture');
  t(1);
  final b = Box();
  final x = b.bump(1);
  if (d()) {
    b.twice();
  }
  final y = Box.make();
  t(9);
}
