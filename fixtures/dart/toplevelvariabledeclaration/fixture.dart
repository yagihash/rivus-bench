import 'package:rivus_bench_rt/rt.dart';

// A top-level initializer runs lazily, at the first read.
int g = init();

int init() {
  p('fixture.dart:6:5 init');
  t(3);
  return 5;
}

void fixture() {
  p('fixture.dart:12:6 fixture');
  t(1);
  t(2);
  final x = g;
  t(4);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int topflow_top_level_write_read = 0;
int lazyflow_top_level_write_read = 20;

void flow_top_level_write_read() {
  p('fixture.dart:26:6 flow_top_level_write_read');
  final a = source();
  final u = 30;
  topflow_top_level_write_read = a;
  final r = topflow_top_level_write_read;
  final l = lazyflow_top_level_write_read;
  sink(r + l);
}

int topflow_top_level_lazy_init = 0;
int lazyflow_top_level_lazy_init = source();

void flow_top_level_lazy_init() {
  p('fixture.dart:39:6 flow_top_level_lazy_init');
  final a = 10;
  final u = 30;
  topflow_top_level_lazy_init = a;
  final r = topflow_top_level_lazy_init;
  final l = lazyflow_top_level_lazy_init;
  sink(r + l);
}

String topflow_top_level_write_read_string = "";
String lazyflow_top_level_write_read_string = "c20";

void flow_top_level_write_read_string() {
  p('fixture.dart:52:6 flow_top_level_write_read_string');
  final a = sourceString();
  final u = "c30";
  topflow_top_level_write_read_string = a;
  final r = topflow_top_level_write_read_string;
  final l = lazyflow_top_level_write_read_string;
  sinkString(r + l);
}

String topflow_top_level_lazy_init_string = "";
String lazyflow_top_level_lazy_init_string = sourceString();

void flow_top_level_lazy_init_string() {
  p('fixture.dart:65:6 flow_top_level_lazy_init_string');
  final a = "c10";
  final u = "c30";
  topflow_top_level_lazy_init_string = a;
  final r = topflow_top_level_lazy_init_string;
  final l = lazyflow_top_level_lazy_init_string;
  sinkString(r + l);
}

int topctrl_1 = 0;
int lazyctrl_1 = 20;

void ctrl_1() {
  p('fixture.dart:78:6 ctrl_1');
  final a = 10;
  final u = source();
  topctrl_1 = a;
  final r = topctrl_1;
  final l = lazyctrl_1;
  sink(r + l);
}

String topctrl_2 = "";
String lazyctrl_2 = "c20";

void ctrl_2() {
  p('fixture.dart:91:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  topctrl_2 = a;
  final r = topctrl_2;
  final l = lazyctrl_2;
  sinkString(r + l);
}

final Map<String, dynamic Function()> flowVariants = {'flow_top_level_write_read': flow_top_level_write_read, 'flow_top_level_lazy_init': flow_top_level_lazy_init, 'flow_top_level_write_read_string': flow_top_level_write_read_string, 'flow_top_level_lazy_init_string': flow_top_level_lazy_init_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
