import 'package:rivus_bench_rt/rt.dart';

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

void flow_objpat_getter_string() {
  p('fixture.dart:38:6 flow_objpat_getter_string');
  final l = ["c10", sourceString()];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  final l = [10, 20];
  final u = source();
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_2() {
  p('fixture.dart:56:6 ctrl_2');
  final l = ["c10", "c20"];
  final u = sourceString();
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter': flow_objpat_getter, 'flow_objpat_getter_string': flow_objpat_getter_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
