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
  // $name and ${expr}: the expression is evaluated when the string is built, a condition inside too.
  final a = Tag(2);
  final s = 'x ${d() ? m3() : m4()} y ${a.n} z $a';
  t(9);
}
