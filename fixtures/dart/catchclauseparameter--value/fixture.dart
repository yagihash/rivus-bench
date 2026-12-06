import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The second parameter of a catch clause is the stack trace.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } catch (e, s) {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_catch_param_value() {
  p('fixture.dart:21:6 flow_catch_param_value');
  final u = 30;
  var x = 20;
  try {
    throw source();
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void flow_catch_param_value_string() {
  p('fixture.dart:33:6 flow_catch_param_value_string');
  final u = "c30";
  var x = "c20";
  try {
    throw sourceString();
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:45:6 ctrl_1');
  final u = 30;
  var x = source();
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:57:6 ctrl_2');
  final u = "c30";
  var x = sourceString();
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value': flow_catch_param_value, 'flow_catch_param_value_string': flow_catch_param_value_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
