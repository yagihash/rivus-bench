import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ?? (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  // The right operand runs only if the left one is null.
  final a = d() ? 5 : null;
  final b = a ?? (d() ? 6 : 7);
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  final $a = p('fixture.dart:21:6 flow_left'); try {
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? source() : null;
  final x = a ?? 20;
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_right() {
  final $a = p('fixture.dart:30:6 flow_right'); try {
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? source();
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_cond() {
  final $a = p('fixture.dart:39:6 flow_cond'); try {
  final c = source();
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:48:6 ctrl_1'); try {
  final c = 30;
  final u = source();
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'flow_cond': flow_cond, 'ctrl_1': ctrl_1};
