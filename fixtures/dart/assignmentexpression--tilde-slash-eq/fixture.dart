import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ~/= (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  var x = d() ? 6 : 3;
  x ~/= 2;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_left() {
  p('fixture.dart:20:6 flow_old_left');
  final u = 30;
  num x = source();
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void flow_right() {
  p('fixture.dart:29:6 flow_right');
  final u = 30;
  num x = 10;
  x ~/= source();
  final y = x.toInt();
  sink(y);
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  final u = source();
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_left': flow_old_left, 'flow_right': flow_right, 'ctrl_1': ctrl_1};
