import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is != (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final a = d() ? 6 : 3;
  if (a != 3) {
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
  final p0 = source();
  final q0 = 20;
  final p = kflow_left(p0);
  final q = kflow_left(q0);
  final r = p != q;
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
  final p0 = 10;
  final q0 = source();
  final p = kflow_right(p0);
  final q = kflow_right(q0);
  final r = p != q;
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
  final p0 = sourceString();
  final q0 = "c20";
  final p = kflow_left_string(p0);
  final q = kflow_left_string(q0);
  final r = p != q;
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
  final p0 = "c10";
  final q0 = sourceString();
  final p = kflow_right_string(p0);
  final q = kflow_right_string(q0);
  final r = p != q;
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
  final p0 = 10;
  final q0 = 20;
  final p = kctrl_1(p0);
  final q = kctrl_1(q0);
  final r = p != q;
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
  final p0 = "c10";
  final q0 = "c20";
  final p = kctrl_2(p0);
  final q = kctrl_2(q0);
  final r = p != q;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left': flow_left, 'flow_right': flow_right, 'flow_left_string': flow_left_string, 'flow_right_string': flow_right_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
