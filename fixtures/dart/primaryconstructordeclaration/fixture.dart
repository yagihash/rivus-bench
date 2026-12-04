import '../../../harness/rt/dart/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class P(final int x, var int y) {
  int z = m2();

  this {
    p('fixture.dart:8:3 P');
    t(4);
  }

  int sum() {
    p('fixture.dart:13:7 P.sum');
    t(3);
    return x + y + z;
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var p = P(1, 2);
  if (d()) {
    p.y = 5;
  }
  var s = p.sum();
  t(9);
}

int m2() {
  p('fixture.dart:31:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_primary_arg_field() {
  p('fixture.dart:39:6 flow_primary_arg_field');
  final a = source();
  final u = 20;
  final r = P(a, 1).x;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = P(a, 1).x;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field': flow_primary_arg_field, 'ctrl_1': ctrl_1};
