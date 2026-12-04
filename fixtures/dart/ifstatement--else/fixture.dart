import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  if (d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_else_then() {
  final $a = p('fixture.dart:16:6 flow_else_then'); try {
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  } else {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_else_else() {
  final $a = p('fixture.dart:29:6 flow_else_else'); try {
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = source();
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_else_cond() {
  final $a = p('fixture.dart:42:6 flow_else_cond'); try {
  int x;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:55:6 ctrl_1'); try {
  int x;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_else_then': flow_else_then, 'flow_else_else': flow_else_else, 'flow_else_cond': flow_else_cond, 'ctrl_1': ctrl_1};
