import 'package:rivus_bench_rt/rt.dart';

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

int kflow_left(int v) {
  p('fixture.dart:23:5 kflow_left');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left() {
  p('fixture.dart:30:6 flow_left');
  final u = 30;
  final l0 = source();
  final r0 = 20;
  final l = kflow_left(l0);
  final rr = kflow_left(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kflow_right(int v) {
  p('fixture.dart:41:5 kflow_right');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_right() {
  p('fixture.dart:48:6 flow_right');
  final u = 30;
  final l0 = 10;
  final r0 = source();
  final l = kflow_right(l0);
  final rr = kflow_right(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

String kflow_left_string(String v) {
  p('fixture.dart:59:8 kflow_left_string');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_left_string() {
  p('fixture.dart:66:6 flow_left_string');
  final u = "c30";
  final l0 = sourceString();
  final r0 = "c20";
  final l = kflow_left_string(l0);
  final rr = kflow_left_string(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

String kflow_right_string(String v) {
  p('fixture.dart:77:8 kflow_right_string');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_right_string() {
  p('fixture.dart:84:6 flow_right_string');
  final u = "c30";
  final l0 = "c10";
  final r0 = sourceString();
  final l = kflow_right_string(l0);
  final rr = kflow_right_string(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kctrl_1(int v) {
  p('fixture.dart:95:5 kctrl_1');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1() {
  p('fixture.dart:102:6 ctrl_1');
  final u = source();
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1(l0);
  final rr = kctrl_1(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

String kctrl_2(String v) {
  p('fixture.dart:113:8 kctrl_2');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctrl_2() {
  p('fixture.dart:120:6 ctrl_2');
  final u = sourceString();
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2(l0);
  final rr = kctrl_2(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'flow_left_string': flow_left_string, 'flow_right_string': flow_right_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
