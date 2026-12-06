import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 3 : 0;
  if (v case > 0) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_caseclause_then() {
  p('fixture.dart:17:6 flow_caseclause_then');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = source();
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_else() {
  p('fixture.dart:31:6 flow_caseclause_else');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = source();
  }
  sink(x);
}

void flow_caseclause_scrutinee() {
  p('fixture.dart:45:6 flow_caseclause_scrutinee');
  int x;
  final s = source();
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_then_string() {
  p('fixture.dart:59:6 flow_caseclause_then_string');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = sourceString();
  } else {
    x = "c20";
  }
  sinkString(x);
}

void flow_caseclause_else_string() {
  p('fixture.dart:73:6 flow_caseclause_else_string');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = sourceString();
  }
  sinkString(x);
}

void flow_caseclause_scrutinee_string() {
  p('fixture.dart:87:6 flow_caseclause_scrutinee_string');
  String x;
  final s = source();
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:101:6 ctrl_1');
  int x;
  final s = 30;
  final u = source();
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:115:6 ctrl_2');
  String x;
  final s = 30;
  final u = sourceString();
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_caseclause_then': flow_caseclause_then, 'flow_caseclause_else': flow_caseclause_else, 'flow_caseclause_scrutinee': flow_caseclause_scrutinee, 'flow_caseclause_then_string': flow_caseclause_then_string, 'flow_caseclause_else_string': flow_caseclause_else_string, 'flow_caseclause_scrutinee_string': flow_caseclause_scrutinee_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
