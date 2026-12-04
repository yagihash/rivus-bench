import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is >>> (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  final a = d() ? 6 : 3;
  final x = a >>> 2;
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  final $a = p('fixture.dart:20:6 flow_left'); try {
  final u = 30;
  final x = source() >>> (20 & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_count() {
  final $a = p('fixture.dart:27:6 flow_count'); try {
  final u = 30;
  final x = 10 >>> (source() & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:34:6 ctrl_1'); try {
  final u = source();
  final x = 10 >>> (20 & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_count': flow_count, 'ctrl_1': ctrl_1};
