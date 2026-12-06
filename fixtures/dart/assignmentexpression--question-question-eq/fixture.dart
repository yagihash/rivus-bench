import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ??= (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // The right operand is not evaluated when the left one is not null.
  int? a = d() ? 5 : null;
  a ??= (d() ? 6 : 7);
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_kept() {
  p('fixture.dart:21:6 flow_kept');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? source() : null;
  x ??= 20;
  sink(x);
}

void flow_null_right() {
  p('fixture.dart:30:6 flow_null_right');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= source();
  sink(x);
}

void flow_cond() {
  p('fixture.dart:39:6 flow_cond');
  final c = source();
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void flow_kept_string() {
  p('fixture.dart:48:6 flow_kept_string');
  final c = 30;
  final u = "c40";
  String? x = c >= 0 && d() ? sourceString() : null;
  x ??= "c20";
  sinkString(x);
}

void flow_null_right_string() {
  p('fixture.dart:57:6 flow_null_right_string');
  final c = 30;
  final u = "c40";
  String? x = c >= 0 && d() ? "c10" : null;
  x ??= sourceString();
  sinkString(x);
}

void flow_cond_string() {
  p('fixture.dart:66:6 flow_cond_string');
  final c = source();
  final u = "c40";
  String? x = c >= 0 && d() ? "c10" : null;
  x ??= "c20";
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:75:6 ctrl_1');
  final c = 30;
  final u = source();
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:84:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  String? x = c >= 0 && d() ? "c10" : null;
  x ??= "c20";
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept': flow_kept, 'flow_null_right': flow_null_right, 'flow_cond': flow_cond, 'flow_kept_string': flow_kept_string, 'flow_null_right_string': flow_null_right_string, 'flow_cond_string': flow_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
