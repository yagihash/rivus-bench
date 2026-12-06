import 'package:rivus_bench_rt/rt.dart';

int twice(int x) {
  p('fixture.dart:3:5 twice');
  t(2);
  return x * 2;
}

void note() {
  p('fixture.dart:9:6 note');
  t(3);
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  if (d()) {
    note();
  }
  var r = twice(4);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_fn_arg_return() {
  p('fixture.dart:26:6 flow_fn_arg_return');
  int pass(int v) {
    p('fixture.dart:28:7 pass');
    return v;
  }
  final a = source();
  final u = 20;
  final r = pass(a);
  sink(r);
}

void flow_fn_arg_return_string() {
  p('fixture.dart:38:6 flow_fn_arg_return_string');
  String pass(String v) {
    p('fixture.dart:40:10 pass');
    return v;
  }
  final a = sourceString();
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:50:6 ctrl_1');
  int pass(int v) {
    p('fixture.dart:52:7 pass');
    return v;
  }
  final a = 10;
  final u = source();
  final r = pass(a);
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:62:6 ctrl_2');
  String pass(String v) {
    p('fixture.dart:64:10 pass');
    return v;
  }
  final a = "c10";
  final u = sourceString();
  final r = pass(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return': flow_fn_arg_return, 'flow_fn_arg_return_string': flow_fn_arg_return_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
