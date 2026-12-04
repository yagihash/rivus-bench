import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is == (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final a = d() ? 6 : 3;
  if (a == 3) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  p('fixture.dart:23:6 flow_left');
  final u = 30;
  final r = (source() & 1) == (20 & 1);
  sink(r ? 1 : 0);
}

void flow_right() {
  p('fixture.dart:30:6 flow_right');
  final u = 30;
  final r = (10 & 1) == (source() & 1);
  sink(r ? 1 : 0);
}

void ctrl_1() {
  p('fixture.dart:37:6 ctrl_1');
  final u = source();
  final r = (10 & 1) == (20 & 1);
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'ctrl_1': ctrl_1};
