import '../../../harness/rt/dart/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class Q(final int x) {
  final int y;

  this : y = x + m2() {
    p('fixture.dart:8:3 Q');
    if (d()) {
      t(3);
    } else {
      t(4);
    }
  }
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  var q = Q(1);
  t(9);
}

int m2() {
  p('fixture.dart:25:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_body_init_field() {
  p('fixture.dart:33:6 flow_body_init_field');
  final a = source();
  final u = 20;
  final r = Q(a).y;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:41:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Q(a).y;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field': flow_body_init_field, 'ctrl_1': ctrl_1};
