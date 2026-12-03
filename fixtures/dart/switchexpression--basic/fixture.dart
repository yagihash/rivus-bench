import '../../../harness/rt/dart/rt.dart';

int arm(int n) {
  p('fixture.dart:3:5 arm');
  t(n);
  return n;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final v = d() ? 1 : (d() ? 2 : 3);
  final r = switch (v) {
    1 => arm(2),
    2 => arm(3),
    _ => arm(4),
  };
  t(r + 10);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_expr_a() {
  p('fixture.dart:24:6 flow_expr_a');
  final s = 40;
  final u = 50;
  final x = switch (s) {
    < 0 => source(),
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_expr_b() {
  p('fixture.dart:36:6 flow_expr_b');
  final s = 40;
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => source(),
    _ => 30,
  };
  sink(x);
}

void flow_expr_default() {
  p('fixture.dart:48:6 flow_expr_default');
  final s = 40;
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => source(),
  };
  sink(x);
}

void flow_expr_scrutinee() {
  p('fixture.dart:60:6 flow_expr_scrutinee');
  final s = source();
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:72:6 ctrl_1');
  final s = 40;
  final u = source();
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}
