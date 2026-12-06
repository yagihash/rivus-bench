import 'package:rivus_bench_rt/rt.dart';

// The arguments are evaluated in the order written, also when the names are in another order.
int n(int v) {
  p('fixture.dart:4:5 n');
  t(v);
  return v;
}

int box({int w = 1, int h = 2}) {
  p('fixture.dart:10:5 box');
  t(5);
  return w * h;
}

int pair(int a, int b) {
  p('fixture.dart:16:5 pair');
  t(6);
  return a - b;
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var r = box(
    h: n(2),
    w: n(3),
  );
  if (d()) {
    r = box(w: 4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h({int w = 0, int h = 0}) {
  p('fixture.dart:37:5 area2flow_named_h');
  return h + w;
}

void flow_named_h() {
  p('fixture.dart:42:6 flow_named_h');
  final u = 30;
  final a = source();
  final b = 20;
  final r = area2flow_named_h(h: a, w: b);
  sink(r);
}

int area2flow_named_w({int w = 0, int h = 0}) {
  p('fixture.dart:51:5 area2flow_named_w');
  return h + w;
}

void flow_named_w() {
  p('fixture.dart:56:6 flow_named_w');
  final u = 30;
  final a = 10;
  final b = source();
  final r = area2flow_named_w(h: a, w: b);
  sink(r);
}

String area2flow_named_h_string({String w = "", String h = ""}) {
  p('fixture.dart:65:8 area2flow_named_h_string');
  return h + w;
}

void flow_named_h_string() {
  p('fixture.dart:70:6 flow_named_h_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final r = area2flow_named_h_string(h: a, w: b);
  sinkString(r);
}

String area2flow_named_w_string({String w = "", String h = ""}) {
  p('fixture.dart:79:8 area2flow_named_w_string');
  return h + w;
}

void flow_named_w_string() {
  p('fixture.dart:84:6 flow_named_w_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final r = area2flow_named_w_string(h: a, w: b);
  sinkString(r);
}

int area2ctrl_1({int w = 0, int h = 0}) {
  p('fixture.dart:93:5 area2ctrl_1');
  return h + w;
}

void ctrl_1() {
  p('fixture.dart:98:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final r = area2ctrl_1(h: a, w: b);
  sink(r);
}

String area2ctrl_2({String w = "", String h = ""}) {
  p('fixture.dart:107:8 area2ctrl_2');
  return h + w;
}

void ctrl_2() {
  p('fixture.dart:112:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2(h: a, w: b);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h': flow_named_h, 'flow_named_w': flow_named_w, 'flow_named_h_string': flow_named_h_string, 'flow_named_w_string': flow_named_w_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
