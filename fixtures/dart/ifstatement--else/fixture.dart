import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  if (d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_else_then() {
  p('fixture.dart:16:6 flow_else_then');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = source();
  } else {
    x = 20;
  }
  sink(x);
}

void flow_else_else() {
  p('fixture.dart:29:6 flow_else_else');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = source();
  }
  sink(x);
}

void flow_else_cond() {
  p('fixture.dart:42:6 flow_else_cond');
  int x;
  final c = source();
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:55:6 ctrl_1');
  int x;
  final c = 30;
  final u = source();
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_else_then': flow_else_then, 'flow_else_else': flow_else_else, 'flow_else_cond': flow_else_cond, 'ctrl_1': ctrl_1};
