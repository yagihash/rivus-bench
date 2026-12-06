import 'package:rivus_bench_rt/rt.dart';

// The default is used when the argument is left out.
int grow(int a, [int b = 10]) {
  p('fixture.dart:4:5 grow');
  if (b > 10) {
    t(2);
  } else {
    t(3);
  }
  return a + b;
}

int scale({int by = 2}) {
  p('fixture.dart:14:5 scale');
  t(4);
  return by;
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  if (d()) {
    grow(1, 20);
  } else {
    grow(1);
  }
  scale();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg(int x, [int y = -5]) {
  p('fixture.dart:34:5 growflow_default_kept_arg');
  return x + y;
}

void flow_default_kept_arg() {
  p('fixture.dart:39:6 flow_default_kept_arg');
  final a = source();
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg(a);
  final r2 = growflow_default_kept_arg(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growflow_default_passed(int x, [int y = -5]) {
  p('fixture.dart:50:5 growflow_default_passed');
  return x + y;
}

void flow_default_passed() {
  p('fixture.dart:55:6 flow_default_passed');
  final a = 10;
  final b = source();
  final u = 30;
  final r1 = growflow_default_passed(a);
  final r2 = growflow_default_passed(-5, b);
  final r = r1 + r2;
  sink(r);
}

String growflow_default_kept_arg_string(String x, [String y = "mark"]) {
  p('fixture.dart:66:8 growflow_default_kept_arg_string');
  return x + y;
}

void flow_default_kept_arg_string() {
  p('fixture.dart:71:6 flow_default_kept_arg_string');
  final a = sourceString();
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string(a);
  final r2 = growflow_default_kept_arg_string("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growflow_default_passed_string(String x, [String y = "mark"]) {
  p('fixture.dart:82:8 growflow_default_passed_string');
  return x + y;
}

void flow_default_passed_string() {
  p('fixture.dart:87:6 flow_default_passed_string');
  final a = "c10";
  final b = sourceString();
  final u = "c30";
  final r1 = growflow_default_passed_string(a);
  final r2 = growflow_default_passed_string("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

int growctrl_1(int x, [int y = -5]) {
  p('fixture.dart:98:5 growctrl_1');
  return x + y;
}

void ctrl_1() {
  p('fixture.dart:103:6 ctrl_1');
  final a = 10;
  final b = 20;
  final u = source();
  final r1 = growctrl_1(a);
  final r2 = growctrl_1(-5, b);
  final r = r1 + r2;
  sink(r);
}

String growctrl_2(String x, [String y = "mark"]) {
  p('fixture.dart:114:8 growctrl_2');
  return x + y;
}

void ctrl_2() {
  p('fixture.dart:119:6 ctrl_2');
  final a = "c10";
  final b = "c20";
  final u = sourceString();
  final r1 = growctrl_2(a);
  final r2 = growctrl_2("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg': flow_default_kept_arg, 'flow_default_passed': flow_default_passed, 'flow_default_kept_arg_string': flow_default_kept_arg_string, 'flow_default_passed_string': flow_default_passed_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
