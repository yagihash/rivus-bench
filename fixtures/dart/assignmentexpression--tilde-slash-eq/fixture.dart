import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ~/= (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  var x = d() ? 6 : 3;
  x ~/= 2;
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_left() {
  final $a = p('fixture.dart:20:6 flow_old_left'); try {
  final u = 30;
  num x = source();
  x ~/= 20;
  final y = x.toInt();
  sink(y);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_right() {
  final $a = p('fixture.dart:29:6 flow_right'); try {
  final u = 30;
  num x = 10;
  x ~/= source();
  final y = x.toInt();
  sink(y);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:38:6 ctrl_1'); try {
  final u = source();
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_old_left': flow_old_left, 'flow_right': flow_right, 'ctrl_1': ctrl_1};
