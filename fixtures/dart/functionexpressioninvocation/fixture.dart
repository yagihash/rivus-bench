import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A closure called at once, and one called through a variable.
  (() => 1)(); // @p 9-10 fixture.dart:7:4 func-lit
  var f = (int x) {
    p('fixture.dart:8:11 func-lit');
    t(2);
    return x + 1;
  };
  var r = f(1);
  if (d()) {
    r = f(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_invoke_arg() {
  p('fixture.dart:22:6 flow_invoke_arg');
  final c = 20;
  final u = 30;
  final a = source();
  final f1 = (int x) {
    p('fixture.dart:27:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:31:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_callee_choice() {
  p('fixture.dart:40:6 flow_callee_choice');
  final c = source();
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:45:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:49:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void flow_invoke_arg_string() {
  p('fixture.dart:58:6 flow_invoke_arg_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final f1 = (String x) {
    p('fixture.dart:63:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:67:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void flow_callee_choice_string() {
  p('fixture.dart:76:6 flow_callee_choice_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:81:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:85:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:94:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:99:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:103:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:112:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:117:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:121:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg': flow_invoke_arg, 'flow_callee_choice': flow_callee_choice, 'flow_invoke_arg_string': flow_invoke_arg_string, 'flow_callee_choice_string': flow_callee_choice_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
