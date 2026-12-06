import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ?? (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // The right operand runs only if the left one is null.
  final a = d() ? 5 : null;
  final b = a ?? (d() ? 6 : 7);
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_left() {
  p('fixture.dart:21:6 flow_left');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? source() : null;
  final x = a ?? 20;
  sink(x);
}

void flow_right() {
  p('fixture.dart:30:6 flow_right');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? source();
  sink(x);
}

void flow_cond() {
  p('fixture.dart:39:6 flow_cond');
  final c = source();
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void flow_left_string() {
  p('fixture.dart:48:6 flow_left_string');
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? sourceString() : null;
  final x = a ?? "c20";
  sinkString(x);
}

void flow_right_string() {
  p('fixture.dart:57:6 flow_right_string');
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? sourceString();
  sinkString(x);
}

void flow_cond_string() {
  p('fixture.dart:66:6 flow_cond_string');
  final c = source();
  final u = "c40";
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:75:6 ctrl_1');
  final c = 30;
  final u = source();
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:84:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'flow_cond': flow_cond, 'flow_left_string': flow_left_string, 'flow_right_string': flow_right_string, 'flow_cond_string': flow_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
