import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is += (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  var x = d() ? 6 : 3;
  x += 2;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_left() {
  p('fixture.dart:20:6 flow_old_left');
  final u = 30;
  var x = source();
  x += 20;
  sink(x);
}

void flow_right() {
  p('fixture.dart:28:6 flow_right');
  final u = 30;
  var x = 10;
  x += source();
  sink(x);
}

void flow_old_left_string() {
  p('fixture.dart:36:6 flow_old_left_string');
  final u = "c30";
  var x = sourceString();
  x += "c20";
  sinkString(x);
}

void flow_right_string() {
  p('fixture.dart:44:6 flow_right_string');
  final u = "c30";
  var x = "c10";
  x += sourceString();
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:52:6 ctrl_1');
  final u = source();
  var x = 10;
  x += 20;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:60:6 ctrl_2');
  final u = sourceString();
  var x = "c10";
  x += "c20";
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_left': flow_old_left, 'flow_right': flow_right, 'flow_old_left_string': flow_old_left_string, 'flow_right_string': flow_right_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
