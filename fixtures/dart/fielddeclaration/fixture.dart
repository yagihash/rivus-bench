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
  static int lazy = 20;
}

void flow_field_write_read() {
  p('fixture.dart:36:6 flow_field_write_read');
  final a = source();
  final u = 30;
  final c = Cellflow_field_write_read();
  c.v = a;
  final r = c.v;
  final l = Cellflow_field_write_read.lazy;
  sink(r + l);
}

class Cellflow_static_lazy_init {
  int v = 0;
  static int lazy = source();
}

void flow_static_lazy_init() {
  p('fixture.dart:52:6 flow_static_lazy_init');
  final a = 10;
  final u = 30;
  final c = Cellflow_static_lazy_init();
  c.v = a;
  final r = c.v;
  final l = Cellflow_static_lazy_init.lazy;
  sink(r + l);
}

class Cellflow_field_write_read_string {
  String v = "";
  static String lazy = "c20";
}

void flow_field_write_read_string() {
  p('fixture.dart:68:6 flow_field_write_read_string');
  final a = sourceString();
  final u = "c30";
  final c = Cellflow_field_write_read_string();
  c.v = a;
  final r = c.v;
  final l = Cellflow_field_write_read_string.lazy;
  sinkString(r + l);
}

class Cellflow_static_lazy_init_string {
  String v = "";
  static String lazy = sourceString();
}

void flow_static_lazy_init_string() {
  p('fixture.dart:84:6 flow_static_lazy_init_string');
  final a = "c10";
  final u = "c30";
  final c = Cellflow_static_lazy_init_string();
  c.v = a;
  final r = c.v;
  final l = Cellflow_static_lazy_init_string.lazy;
  sinkString(r + l);
}

class Cellctrl_1 {
  int v = 0;
  static int lazy = 20;
}

void ctrl_1() {
  p('fixture.dart:100:6 ctrl_1');
  final a = 10;
  final u = source();
  final c = Cellctrl_1();
  c.v = a;
  final r = c.v;
  final l = Cellctrl_1.lazy;
  sink(r + l);
}

class Cellctrl_2 {
  String v = "";
  static String lazy = "c20";
}

void ctrl_2() {
  p('fixture.dart:116:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final c = Cellctrl_2();
  c.v = a;
  final r = c.v;
  final l = Cellctrl_2.lazy;
  sinkString(r + l);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_write_read': flow_field_write_read, 'flow_static_lazy_init': flow_static_lazy_init, 'flow_field_write_read_string': flow_field_write_read_string, 'flow_static_lazy_init_string': flow_static_lazy_init_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
