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
  final c = 0;
  final u = 0;
  if (c >= 0 && d()) {
    x = source();
  } else {
    x = 0;
  }
  sink(x);
}

void flow_else_else() {
  p('fixture.dart:29:6 flow_else_else');
  int x;
  final c = 0;
  final u = 0;
  if (c >= 0 && d()) {
    x = 0;
  } else {
    x = source();
  }
  sink(x);
}

void flow_else_cond() {
  p('fixture.dart:42:6 flow_else_cond');
  int x;
  final c = source();
  final u = 0;
  if (c >= 0 && d()) {
    x = 0;
  } else {
    x = 0;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:55:6 ctrl_1');
  int x;
  final c = 0;
  final u = source();
  if (c >= 0 && d()) {
    x = 0;
  } else {
    x = 0;
  }
  sink(x);
}
