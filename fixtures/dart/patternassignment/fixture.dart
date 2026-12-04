import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The right side is built first, then the two variables are assigned: a swap.
  var a = d() ? 1 : 2;
  var b = 5;
  (a, b) = (b, a);
  if (b == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_patassign_swap() {
  p('fixture.dart:20:6 flow_patassign_swap');
  var a = 10;
  var b = source();
  final u = 30;
  (a, b) = (b, a);
  sink(a);
}

void ctrl_1() {
  p('fixture.dart:29:6 ctrl_1');
  var a = 10;
  var b = 20;
  final u = source();
  (a, b) = (b, a);
  sink(a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patassign_swap': flow_patassign_swap, 'ctrl_1': ctrl_1};
