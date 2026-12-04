import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_switch_a() {
  final $a = p('fixture.dart:20:6 flow_switch_a'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_switch_b() {
  final $a = p('fixture.dart:37:6 flow_switch_b'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_switch_default() {
  final $a = p('fixture.dart:54:6 flow_switch_default'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_switch_scrutinee() {
  final $a = p('fixture.dart:71:6 flow_switch_scrutinee'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:88:6 ctrl_1'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_switch_a': flow_switch_a, 'flow_switch_b': flow_switch_b, 'flow_switch_default': flow_switch_default, 'flow_switch_scrutinee': flow_switch_scrutinee, 'ctrl_1': ctrl_1};
