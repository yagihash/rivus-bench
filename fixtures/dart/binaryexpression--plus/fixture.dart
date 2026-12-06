import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is + (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final a = d() ? 6 : 3;
  final x = a + 2;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  p('fixture.dart:20:6 flow_left');
  final u = 30;
  final x = source() + 20;
  sink(x);
}

void flow_right() {
  p('fixture.dart:27:6 flow_right');
  final u = 30;
  final x = 10 + source();
  sink(x);
}

void flow_left_string() {
  p('fixture.dart:34:6 flow_left_string');
  final u = "c30";
  final x = sourceString() + "c20";
  sinkString(x);
}

void flow_right_string() {
  p('fixture.dart:41:6 flow_right_string');
  final u = "c30";
  final x = "c10" + sourceString();
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:48:6 ctrl_1');
  final u = source();
  final x = 10 + 20;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:55:6 ctrl_2');
  final u = sourceString();
  final x = "c10" + "c20";
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'flow_left_string': flow_left_string, 'flow_right_string': flow_right_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
