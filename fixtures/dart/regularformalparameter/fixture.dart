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
  return x * 2;
}

void flow_regular_arg_param() {
  p('fixture.dart:41:6 flow_regular_arg_param');
  final a = source();
  final u = 20;
  final r = twiceflow_regular_arg_param(a);
  sink(r);
}

int twicectrl_1(x) {
  p('fixture.dart:49:5 twicectrl_1');
  return x * 2;
}

void ctrl_1() {
  p('fixture.dart:54:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = twicectrl_1(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param': flow_regular_arg_param, 'ctrl_1': ctrl_1};
