import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int n;
  for (n = 0; n < 2 && d(); n++) {
    t(2);
  }
  t(3 + n);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forexpr_init() {
  p('fixture.dart:16:6 flow_forexpr_init');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = source(); c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void flow_forexpr_skip() {
  p('fixture.dart:29:6 flow_forexpr_skip');
  int n;
  var x = source();
  final c = 30;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void flow_forexpr_cond() {
  p('fixture.dart:42:6 flow_forexpr_cond');
  int n;
  var x = 20;
  final c = source();
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void flow_forexpr_init_string() {
  p('fixture.dart:55:6 flow_forexpr_init_string');
  String n;
  var x = "c20";
  final c = 30;
  final u = "c40";
  for (n = sourceString(); c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

void flow_forexpr_skip_string() {
  p('fixture.dart:68:6 flow_forexpr_skip_string');
  String n;
  var x = sourceString();
  final c = 30;
  final u = "c40";
  for (n = "c10"; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

void flow_forexpr_cond_string() {
  p('fixture.dart:81:6 flow_forexpr_cond_string');
  String n;
  var x = "c20";
  final c = source();
  final u = "c40";
  for (n = "c10"; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:94:6 ctrl_1');
  int n;
  var x = 20;
  final c = 30;
  final u = source();
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:107:6 ctrl_2');
  String n;
  var x = "c20";
  final c = 30;
  final u = sourceString();
  for (n = "c10"; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forexpr_init': flow_forexpr_init, 'flow_forexpr_skip': flow_forexpr_skip, 'flow_forexpr_cond': flow_forexpr_cond, 'flow_forexpr_init_string': flow_forexpr_init_string, 'flow_forexpr_skip_string': flow_forexpr_skip_string, 'flow_forexpr_cond_string': flow_forexpr_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
