import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  if (d()) {
    t(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_if_then() {
  final $a = p('fixture.dart:14:6 flow_if_then'); try {
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_if_skip() {
  final $a = p('fixture.dart:25:6 flow_if_skip'); try {
  var x = source();
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_if_cond() {
  final $a = p('fixture.dart:36:6 flow_if_cond'); try {
  var x = 10;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:47:6 ctrl_1'); try {
  var x = 10;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_if_then': flow_if_then, 'flow_if_skip': flow_if_skip, 'flow_if_cond': flow_if_cond, 'ctrl_1': ctrl_1};
