import 'package:rivus_bench_rt/rt.dart';

class A {
  int a = 0;

  int m() {
    p('fixture.dart:6:7 A.m');
    t(2);
    return a;
  }
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  t(1);
  final a = A();
  a.a = 4;
  if (d()) {
    a.m();
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read {
  int s = 0;
  int take() {
    p('fixture.dart:28:7 Slotflow_body_field_write_read.take');
    return s;
  }
}

void flow_body_field_write_read() {
  p('fixture.dart:34:6 flow_body_field_write_read');
  final a = source();
  final u = 20;
  final o = Slotflow_body_field_write_read();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1 {
  int s = 0;
  int take() {
    p('fixture.dart:46:7 Slotctrl_1.take');
    return s;
  }
}

void ctrl_1() {
  p('fixture.dart:52:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Slotctrl_1();
  o.s = a;
  final r = o.take();
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read': flow_body_field_write_read, 'ctrl_1': ctrl_1};
