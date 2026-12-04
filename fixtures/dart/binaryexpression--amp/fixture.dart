import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is & (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final a = d() ? 6 : 3;
  final x = a & 2;
  t(2);
  // On bool these do not short-circuit: both operands are evaluated.
  final y = d() & d();
  if (y) {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  p('fixture.dart:25:6 flow_left');
  final u = 30;
  final x = source() & 20;
  final y = x.toInt();
  sink(y);
}

void flow_right() {
  p('fixture.dart:33:6 flow_right');
  final u = 30;
  final x = 10 & source();
  final y = x.toInt();
  sink(y);
}

void ctrl_1() {
  p('fixture.dart:41:6 ctrl_1');
  final u = source();
  final x = 10 & 20;
  final y = x.toInt();
  sink(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'ctrl_1': ctrl_1};
