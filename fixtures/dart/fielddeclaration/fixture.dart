import 'package:rivus_bench_rt/rt.dart';

int init() {
  p('fixture.dart:3:5 init');
  t(2);
  return 5;
}

// Instance field initializers run, in order, each time an object is made.
class A {
  int a = init();
  int b = 7;
  static int s = init();
  late int l = init();
}

void fixture() {
  p('fixture.dart:17:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    final x = a.l;
  }
  final b = A();
  t(10 + a.b + A.s);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_field_write_read {
  int v = 0;
}

void flow_field_write_read() {
  p('fixture.dart:35:6 flow_field_write_read');
  final a = source();
  final u = 20;
  final c = Cellflow_field_write_read();
  c.v = a;
  final r = c.v;
  sink(r);
}

class Cellflow_field_write_read_string {
  String v = "";
}

void flow_field_write_read_string() {
  p('fixture.dart:49:6 flow_field_write_read_string');
  final a = sourceString();
  final u = "c20";
  final c = Cellflow_field_write_read_string();
  c.v = a;
  final r = c.v;
  sinkString(r);
}

class Cellctrl_1 {
  int v = 0;
}

void ctrl_1() {
  p('fixture.dart:63:6 ctrl_1');
  final a = 10;
  final u = source();
  final c = Cellctrl_1();
  c.v = a;
  final r = c.v;
  sink(r);
}

class Cellctrl_2 {
  String v = "";
}

void ctrl_2() {
  p('fixture.dart:77:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final c = Cellctrl_2();
  c.v = a;
  final r = c.v;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_write_read': flow_field_write_read, 'flow_field_write_read_string': flow_field_write_read_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
