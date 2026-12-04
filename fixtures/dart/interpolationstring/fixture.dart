import '../../../harness/rt/dart/rt.dart';

class Tag {
  final int n;
  Tag(this.n);

  @override
  String toString() {
    p('fixture.dart:8:10 Tag.toString');
    t(2);
    return 'tag$n';
  }
}

int m3() {
  p('fixture.dart:15:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:21:5 m4');
  t(4);
  return 4;
}

void fixture() {
  p('fixture.dart:27:6 fixture');
  t(1);
  // The text between the interpolations makes no call; the expressions run in written order.
  final s = 'one ${m3()} two ${m4()} three';
  final t2 = 'plain text';
  if (d()) {
    final u = 'again ${m4()}';
  }
  t(9);
}
