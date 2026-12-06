import 'package:rivus_bench_rt/rt.dart';

int sum(int a, int b) {
  p('fixture.dart:3:5 sum');
  t(2);
  return a + b;
}

// A parameter without a type, and one with a function type.
int twice(x) {
  p('fixture.dart:10:5 twice');
  t(3);
  return x * 2;
}

typedef Thunk = int Function();

int run(Thunk f) {
  p('fixture.dart:18:5 run');
  t(4);
  return f();
}

void fixture() {
  p('fixture.dart:24:6 fixture');
  t(1);
  var r = sum(1, 2);
  if (d()) {
    r = twice(r);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param(x) {
  p('fixture.dart:36:5 twiceflow_regular_arg_param');
  return x + x;
}

void flow_regular_arg_param() {
  p('fixture.dart:41:6 flow_regular_arg_param');
  final a = source();
  final u = 20;
  final r = twiceflow_regular_arg_param(a);
  sink(r);
}

String twiceflow_regular_arg_param_string(x) {
  p('fixture.dart:49:8 twiceflow_regular_arg_param_string');
  return x + x;
}

void flow_regular_arg_param_string() {
  p('fixture.dart:54:6 flow_regular_arg_param_string');
  final a = sourceString();
  final u = "c20";
  final r = twiceflow_regular_arg_param_string(a);
  sinkString(r);
}

int twicectrl_1(x) {
  p('fixture.dart:62:5 twicectrl_1');
  return x + x;
}

void ctrl_1() {
  p('fixture.dart:67:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = twicectrl_1(a);
  sink(r);
}

String twicectrl_2(x) {
  p('fixture.dart:75:8 twicectrl_2');
  return x + x;
}

void ctrl_2() {
  p('fixture.dart:80:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = twicectrl_2(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param': flow_regular_arg_param, 'flow_regular_arg_param_string': flow_regular_arg_param_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
