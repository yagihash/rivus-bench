import 'package:rivus_bench_rt/rt.dart';

class A {
  int m() {
    p('fixture.dart:4:7 A.m');
    t(2);
    return 1;
  }
}

void fixture() {
  p('fixture.dart:11:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    a.m();
  }
  a.m();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg {
  int give(int v) {
    p('fixture.dart:25:7 Heldflow_class_method_arg.give');
    return v;
  }
}

void flow_class_method_arg() {
  p('fixture.dart:31:6 flow_class_method_arg');
  final a = source();
  final u = 20;
  final h = Heldflow_class_method_arg();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1 {
  int give(int v) {
    p('fixture.dart:41:7 Heldctrl_1.give');
    return v;
  }
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = Heldctrl_1();
  final r = h.give(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg': flow_class_method_arg, 'ctrl_1': ctrl_1};
