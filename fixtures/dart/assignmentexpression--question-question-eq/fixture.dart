import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ??= (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // The right operand is not evaluated when the left one is not null.
  int? a = d() ? 5 : null;
  a ??= (d() ? 6 : 7);
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_kept() {
  p('fixture.dart:21:6 flow_kept');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? source() : null;
  x ??= 20;
  sink(x);
}

void flow_null_right() {
  p('fixture.dart:30:6 flow_null_right');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= source();
  sink(x);
}

void flow_cond() {
  p('fixture.dart:39:6 flow_cond');
  final c = source();
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:48:6 ctrl_1');
  final c = 30;
  final u = source();
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept': flow_kept, 'flow_null_right': flow_null_right, 'flow_cond': flow_cond, 'ctrl_1': ctrl_1};
