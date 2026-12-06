import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The first guard can fail; control then goes to the next case.
  final v = d() ? 7 : 2;
  switch (v) {
    case > 1 when d():
      t(2);
    case > 1:
      t(3);
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_guard_pass() {
  p('fixture.dart:21:6 flow_guard_pass');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = source();
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_fail() {
  p('fixture.dart:38:6 flow_guard_fail');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = source();
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_default() {
  p('fixture.dart:55:6 flow_guard_default');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = source();
  }
  sink(x);
}

void flow_guard_cond() {
  p('fixture.dart:72:6 flow_guard_cond');
  var x = 0;
  final c = source();
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_pass_string() {
  p('fixture.dart:89:6 flow_guard_pass_string');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = sourceString();
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_guard_fail_string() {
  p('fixture.dart:106:6 flow_guard_fail_string');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = sourceString();
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_guard_default_string() {
  p('fixture.dart:123:6 flow_guard_default_string');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = sourceString();
  }
  sinkString(x);
}

void flow_guard_cond_string() {
  p('fixture.dart:140:6 flow_guard_cond_string');
  var x = "";
  final c = source();
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:157:6 ctrl_1');
  var x = 0;
  final c = 40;
  final u = source();
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:174:6 ctrl_2');
  var x = "";
  final c = 40;
  final u = sourceString();
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_pass': flow_guard_pass, 'flow_guard_fail': flow_guard_fail, 'flow_guard_default': flow_guard_default, 'flow_guard_cond': flow_guard_cond, 'flow_guard_pass_string': flow_guard_pass_string, 'flow_guard_fail_string': flow_guard_fail_string, 'flow_guard_default_string': flow_guard_default_string, 'flow_guard_cond_string': flow_guard_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
