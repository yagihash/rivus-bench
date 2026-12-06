import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var base = 10;
  // A local function sees the variables around it.
  int plus(int a) {
    p('fixture.dart:8:7 plus');
    t(2);
    return a + base;
  }
  var r = plus(1);
  if (d()) {
    base = 20;
    r = plus(2);
  }
  // A local function can call itself.
  int down(int n) {
    p('fixture.dart:19:7 down');
    if (n > 0) {
      t(3);
      return down(n - 1);
    }
    return 0;
  }
  r = down(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_localfn_capture() {
  p('fixture.dart:33:6 flow_localfn_capture');
  final a = source();
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:38:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_arg() {
  p('fixture.dart:46:6 flow_localfn_arg');
  final a = 10;
  final b = source();
  final u = 30;
  int pick(int v) {
    p('fixture.dart:51:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:59:6 ctrl_1');
  final a = 10;
  final b = 20;
  final u = source();
  int pick(int v) {
    p('fixture.dart:64:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture': flow_localfn_capture, 'flow_localfn_arg': flow_localfn_arg, 'ctrl_1': ctrl_1};
