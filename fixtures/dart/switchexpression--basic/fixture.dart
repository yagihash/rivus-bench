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
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => source(),
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void flow_expr_b() {
  p('fixture.dart:37:6 flow_expr_b');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => source(),
    _ => 30,
  };
  sink(x);
}

void flow_expr_default() {
  p('fixture.dart:50:6 flow_expr_default');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => source(),
  };
  sink(x);
}

void flow_expr_scrutinee() {
  p('fixture.dart:63:6 flow_expr_scrutinee');
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:76:6 ctrl_1');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = source();
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_expr_a': flow_expr_a, 'flow_expr_b': flow_expr_b, 'flow_expr_default': flow_expr_default, 'flow_expr_scrutinee': flow_expr_scrutinee, 'ctrl_1': ctrl_1};
