import '../../../harness/rt/dart/rt.dart';

// An object pattern reads each field through its getter: a call the source does not write.
class A {
  int get x {
    p('fixture.dart:5:11 A.x');
    t(2);
    return 1;
  }

  int get y => 2; // @p 15-16 fixture.dart:11:11 A.y
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  // The type test comes first; then the getters are called, in the order the fields are written.
  final Object o = d() ? A() : 'a';
  if (o case A(x: var v, :var y)) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_objpat_getter() {
  p('fixture.dart:29:6 flow_objpat_getter');
  final l = [10, source()];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  final l = [10, 20];
  final u = source();
  if (l case List(last: var v)) {
    sink(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter': flow_objpat_getter, 'ctrl_1': ctrl_1};
