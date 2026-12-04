import '../../../harness/rt/dart/rt.dart';

int arm(int n) {
  final $a = p('fixture.dart:3:5 arm'); try {
  t(n);
  return n;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  final v = d() ? 1 : (d() ? 2 : 3);
  final r = switch (v) {
    1 => arm(2),
    2 => arm(3),
    _ => arm(4),
  };
  t(r + 10);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_expr_a() {
  final $a = p('fixture.dart:24:6 flow_expr_a'); try {
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => source(),
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_expr_b() {
  final $a = p('fixture.dart:37:6 flow_expr_b'); try {
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => source(),
    _ => 30,
  };
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_expr_default() {
  final $a = p('fixture.dart:50:6 flow_expr_default'); try {
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => source(),
  };
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_expr_scrutinee() {
  final $a = p('fixture.dart:63:6 flow_expr_scrutinee'); try {
  final w = source();
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:76:6 ctrl_1'); try {
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = source();
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_expr_a': flow_expr_a, 'flow_expr_b': flow_expr_b, 'flow_expr_default': flow_expr_default, 'flow_expr_scrutinee': flow_expr_scrutinee, 'ctrl_1': ctrl_1};
