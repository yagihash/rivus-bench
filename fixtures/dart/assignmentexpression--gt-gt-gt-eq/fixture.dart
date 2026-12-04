import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is >>>= (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  var x = d() ? 6 : 3;
  x >>>= 2;
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_left() {
  final $a = p('fixture.dart:20:6 flow_old_left'); try {
  final u = 30;
  var x = source();
  x >>>= (20 & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_count() {
  final $a = p('fixture.dart:28:6 flow_count'); try {
  final u = 30;
  var x = 10;
  x >>>= (source() & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:36:6 ctrl_1'); try {
  final u = source();
  var x = 10;
  x >>>= (20 & 7);
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_old_left': flow_old_left, 'flow_count': flow_count, 'ctrl_1': ctrl_1};
