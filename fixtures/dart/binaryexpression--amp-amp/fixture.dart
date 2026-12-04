import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is && (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  // Short-circuit: the right operand runs only if the left one does not decide the result.
  if (d() && d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_then() {
  final $a = p('fixture.dart:23:6 flow_then'); try {
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_skip() {
  final $a = p('fixture.dart:34:6 flow_skip'); try {
  var x = source();
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_short_circuit() {
  final $a = p('fixture.dart:45:6 flow_short_circuit'); try {
  var x = 10;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:56:6 ctrl_1'); try {
  var x = 10;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_then': flow_then, 'flow_skip': flow_skip, 'flow_short_circuit': flow_short_circuit, 'ctrl_1': ctrl_1};
