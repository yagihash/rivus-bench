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
  var r = pair(
    n(2),
    n(3),
  );
  if (d()) {
    r = pair(4, 5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sub2(int a, int b) {
  p('fixture.dart:37:5 sub2');
  return a - b;
}

void flow_first() {
  p('fixture.dart:42:6 flow_first');
  final u = 30;
  final a = source();
  final b = 20;
  final r = sub2(a, b);
  sink(r);
}

void flow_second() {
  p('fixture.dart:51:6 flow_second');
  final u = 30;
  final a = 10;
  final b = source();
  final r = sub2(a, b);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:60:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final r = sub2(a, b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first': flow_first, 'flow_second': flow_second, 'ctrl_1': ctrl_1};
