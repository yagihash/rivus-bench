import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `case` with a guard; the else branch runs when the pattern or the guard fails.
  final v = d() ? 3 : 0;
  if (v case > 0 when d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_ifcase_bound() {
  p('fixture.dart:18:6 flow_ifcase_bound');
  final a = source();
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void flow_ifcase_skip() {
  p('fixture.dart:30:6 flow_ifcase_skip');
  final a = 10;
  var x = source();
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void flow_ifcase_cond() {
  p('fixture.dart:42:6 flow_ifcase_cond');
  final a = 10;
  var x = 20;
  final c = source();
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void flow_ifcase_bound_string() {
  p('fixture.dart:54:6 flow_ifcase_bound_string');
  final a = sourceString();
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

void flow_ifcase_skip_string() {
  p('fixture.dart:66:6 flow_ifcase_skip_string');
  final a = "c10";
  var x = sourceString();
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

void flow_ifcase_cond_string() {
  p('fixture.dart:78:6 flow_ifcase_cond_string');
  final a = "c10";
  var x = "c20";
  final c = source();
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:90:6 ctrl_1');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = source();
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:102:6 ctrl_2');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = sourceString();
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifcase_bound': flow_ifcase_bound, 'flow_ifcase_skip': flow_ifcase_skip, 'flow_ifcase_cond': flow_ifcase_cond, 'flow_ifcase_bound_string': flow_ifcase_bound_string, 'flow_ifcase_skip_string': flow_ifcase_skip_string, 'flow_ifcase_cond_string': flow_ifcase_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
