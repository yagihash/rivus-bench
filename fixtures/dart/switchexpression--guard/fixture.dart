import 'package:rivus_bench_rt/rt.dart';

int arm(int n) {
  p('fixture.dart:3:5 arm');
  t(n);
  return n;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // The guard of the first case can fail; the next case is then tried.
  final v = d() ? 7 : 2;
  final r = switch (v) {
    > 1 when d() => arm(2),
    > 1 => arm(3),
    _ => arm(4),
  };
  t(r + 10);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_guard_a() {
  p('fixture.dart:25:6 flow_guard_a');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => source(),
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_b() {
  p('fixture.dart:38:6 flow_guard_b');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => source(),
    _ => 30,
  };
  sink(x);
}

void flow_guard_default() {
  p('fixture.dart:51:6 flow_guard_default');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => source(),
  };
  sink(x);
}

void flow_guard_scrutinee() {
  p('fixture.dart:64:6 flow_guard_scrutinee');
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_guard_a_string() {
  p('fixture.dart:77:6 flow_guard_a_string');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => sourceString(),
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void flow_guard_b_string() {
  p('fixture.dart:90:6 flow_guard_b_string');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => sourceString(),
    _ => "c30",
  };
  sinkString(x);
}

void flow_guard_default_string() {
  p('fixture.dart:103:6 flow_guard_default_string');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => sourceString(),
  };
  sinkString(x);
}

void flow_guard_scrutinee_string() {
  p('fixture.dart:116:6 flow_guard_scrutinee_string');
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:129:6 ctrl_1');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = source();
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:142:6 ctrl_2');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = sourceString();
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_a': flow_guard_a, 'flow_guard_b': flow_guard_b, 'flow_guard_default': flow_guard_default, 'flow_guard_scrutinee': flow_guard_scrutinee, 'flow_guard_a_string': flow_guard_a_string, 'flow_guard_b_string': flow_guard_b_string, 'flow_guard_default_string': flow_guard_default_string, 'flow_guard_scrutinee_string': flow_guard_scrutinee_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
