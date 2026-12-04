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
  // toString() of the interpolated object runs when the string is built, in order.
  final a = Tag(1);
  final s = 'a $a b ${m3()} c';
  if (d()) {
    final u = '$a$a';
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_to_string() {
  p('fixture.dart:41:6 flow_to_string');
  final a = source();
  final u = 20;
  final o = Tag(a);
  final s = 'v${o}';
  final p = s.substring(4);
  final r = int.parse(p);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:52:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Tag(a);
  final s = 'v${o}';
  final p = s.substring(4);
  final r = int.parse(p);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string': flow_to_string, 'ctrl_1': ctrl_1};
