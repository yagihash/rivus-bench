import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  if (d()) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_if_then() {
  p('fixture.dart:14:6 flow_if_then');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  }
  sink(x);
}

void flow_if_skip() {
  p('fixture.dart:25:6 flow_if_skip');
  var x = source();
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void flow_if_cond() {
  p('fixture.dart:36:6 flow_if_cond');
  var x = 10;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_if_then': flow_if_then, 'flow_if_skip': flow_if_skip, 'flow_if_cond': flow_if_cond, 'ctrl_1': ctrl_1};
