import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 5 : (d() ? -3 : 0);
  switch (v) {
    case < 0:
      t(2);
    case >= 5:
      t(3);
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_switch_a() {
  p('fixture.dart:20:6 flow_switch_a');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = source();
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_b() {
  p('fixture.dart:37:6 flow_switch_b');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = source();
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_default() {
  p('fixture.dart:54:6 flow_switch_default');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = source();
  }
  sink(x);
}

void flow_switch_scrutinee() {
  p('fixture.dart:71:6 flow_switch_scrutinee');
  int x;
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_switch_a_string() {
  p('fixture.dart:88:6 flow_switch_a_string');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = sourceString();
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_switch_b_string() {
  p('fixture.dart:105:6 flow_switch_b_string');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = sourceString();
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_switch_default_string() {
  p('fixture.dart:122:6 flow_switch_default_string');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = sourceString();
  }
  sinkString(x);
}

void flow_switch_scrutinee_string() {
  p('fixture.dart:139:6 flow_switch_scrutinee_string');
  String x;
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:156:6 ctrl_1');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = source();
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:173:6 ctrl_2');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = sourceString();
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_switch_a': flow_switch_a, 'flow_switch_b': flow_switch_b, 'flow_switch_default': flow_switch_default, 'flow_switch_scrutinee': flow_switch_scrutinee, 'flow_switch_a_string': flow_switch_a_string, 'flow_switch_b_string': flow_switch_b_string, 'flow_switch_default_string': flow_switch_default_string, 'flow_switch_scrutinee_string': flow_switch_scrutinee_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
