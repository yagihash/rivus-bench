import 'package:rivus_bench_rt/rt.dart';

// A call by name, with and without type arguments.
T first<T>(T a, T b) {
  p('fixture.dart:4:3 first');
  t(2);
  return a;
}

void fixture() {
  p('fixture.dart:10:6 fixture');
  t(1);
  var a = first<int>(1, 2);
  if (d()) {
    var b = first('a', 'b');
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result(int a) {
  p('fixture.dart:22:5 idfnflow_fn_arg_result');
  return a;
}

void flow_fn_arg_result() {
  p('fixture.dart:27:6 flow_fn_arg_result');
  final u = 20;
  final a = source();
  final r = idfnflow_fn_arg_result(a);
  sink(r);
}

String idfnflow_fn_arg_result_string(String a) {
  p('fixture.dart:35:8 idfnflow_fn_arg_result_string');
  return a;
}

void flow_fn_arg_result_string() {
  p('fixture.dart:40:6 flow_fn_arg_result_string');
  final u = "c20";
  final a = sourceString();
  final r = idfnflow_fn_arg_result_string(a);
  sinkString(r);
}

int idfnctrl_1(int a) {
  p('fixture.dart:48:5 idfnctrl_1');
  return a;
}

void ctrl_1() {
  p('fixture.dart:53:6 ctrl_1');
  final u = source();
  final a = 10;
  final r = idfnctrl_1(a);
  sink(r);
}

String idfnctrl_2(String a) {
  p('fixture.dart:61:8 idfnctrl_2');
  return a;
}

void ctrl_2() {
  p('fixture.dart:66:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final r = idfnctrl_2(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result': flow_fn_arg_result, 'flow_fn_arg_result_string': flow_fn_arg_result_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
