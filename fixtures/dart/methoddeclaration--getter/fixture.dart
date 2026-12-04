import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  int get n {
    p('fixture.dart:6:11 Box.n');
    t(2);
    return _n;
  }

  int get twice => _n * 2; // @p 19-25 fixture.dart:12:11 Box.twice

  @override
  String toString() {
    p('fixture.dart:15:10 Box.toString');
    t(3);
    return 'box';
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  final b = Box();
  final x = b.n;
  if (d()) {
    final y = b.twice;
  }
  final s = 'is $b';
  t(9);
}
