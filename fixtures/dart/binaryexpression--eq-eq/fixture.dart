import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is == (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  final a = d() ? 6 : 3;
  if (a == 3) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  final $a = p('fixture.dart:23:6 flow_left'); try {
  final u = 30;
  final r = (source() & 1) == (20 & 1);
  sink(r ? 1 : 0);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_right() {
  final $a = p('fixture.dart:30:6 flow_right'); try {
  final u = 30;
  final r = (10 & 1) == (source() & 1);
  sink(r ? 1 : 0);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:37:6 ctrl_1'); try {
  final u = source();
  final r = (10 & 1) == (20 & 1);
  sink(r ? 1 : 0);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'ctrl_1': ctrl_1};
