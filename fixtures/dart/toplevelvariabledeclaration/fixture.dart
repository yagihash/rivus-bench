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

void flow_top_level_write_read() {
  p('fixture.dart:25:6 flow_top_level_write_read');
  final a = source();
  final u = 20;
  topflow_top_level_write_read = a;
  final r = topflow_top_level_write_read;
  sink(r);
}

String topflow_top_level_write_read_string = "";

void flow_top_level_write_read_string() {
  p('fixture.dart:36:6 flow_top_level_write_read_string');
  final a = sourceString();
  final u = "c20";
  topflow_top_level_write_read_string = a;
  final r = topflow_top_level_write_read_string;
  sinkString(r);
}

int topctrl_1 = 0;

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  final a = 10;
  final u = source();
  topctrl_1 = a;
  final r = topctrl_1;
  sink(r);
}

String topctrl_2 = "";

void ctrl_2() {
  p('fixture.dart:58:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  topctrl_2 = a;
  final r = topctrl_2;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_top_level_write_read': flow_top_level_write_read, 'flow_top_level_write_read_string': flow_top_level_write_read_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
