import 'package:rivus_bench_rt/rt.dart';

int pick(int n) {
  p('fixture.dart:3:5 pick');
  t(n);
  return n;
}

int early() {
  p('fixture.dart:9:5 early');
  if (d()) {
    t(3);
    return 1;
  }
  t(4);
  return 2;
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  // return leaves early on one path and at the end on the other.
  final r = early();
  t(r + 10);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early(int v, int w, int c) {
  p('fixture.dart:30:5 fflow_return_early');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early() {
  p('fixture.dart:38:6 flow_return_early');
  final a = source();
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early(a, b, c);
  sink(r);
}

int fflow_return_late(int v, int w, int c) {
  p('fixture.dart:48:5 fflow_return_late');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_late() {
  p('fixture.dart:56:6 flow_return_late');
  final a = 10;
  final b = source();
  final c = 30;
  final u = 40;
  final r = fflow_return_late(a, b, c);
  sink(r);
}

int fflow_return_cond(int v, int w, int c) {
  p('fixture.dart:66:5 fflow_return_cond');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond() {
  p('fixture.dart:74:6 flow_return_cond');
  final a = 10;
  final b = 20;
  final c = source();
  final u = 40;
  final r = fflow_return_cond(a, b, c);
  sink(r);
}

int fctrl_1(int v, int w, int c) {
  p('fixture.dart:84:5 fctrl_1');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1() {
  p('fixture.dart:92:6 ctrl_1');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = source();
  final r = fctrl_1(a, b, c);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early': flow_return_early, 'flow_return_late': flow_return_late, 'flow_return_cond': flow_return_cond, 'ctrl_1': ctrl_1};
