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

int area2({int w = 1, int h = 2}) {
  p('fixture.dart:37:5 area2');
  return w - h;
}

void flow_named_h() {
  p('fixture.dart:42:6 flow_named_h');
  final u = 30;
  final a = source();
  final b = 20;
  final r = area2(h: a, w: b);
  sink(r);
}

void flow_named_w() {
  p('fixture.dart:51:6 flow_named_w');
  final u = 30;
  final a = 10;
  final b = source();
  final r = area2(h: a, w: b);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:60:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final r = area2(h: a, w: b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h': flow_named_h, 'flow_named_w': flow_named_w, 'ctrl_1': ctrl_1};
