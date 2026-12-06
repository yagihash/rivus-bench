import 'package:rivus_bench_rt/rt.dart';

class Counter {
  int n = 0;

  int bump(int by) {
    p('fixture.dart:6:7 Counter.bump');
    n += by;
    t(2);
    return n;
  }

  void reset() {
    p('fixture.dart:13:8 Counter.reset');
    n = 0;
    t(3);
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var c = Counter();
  c.bump(1);
  if (d()) {
    c.reset();
  }
  var r = c.bump(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fx {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fx? next;
  int get v {
    p('fixture.dart:39:11 Fx.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:43:7 Fx.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:47:8 Fx.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:51:7 Fx.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:55:7 Fx.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:59:7 Fx.call');
    return a;
  }
}

void flow_method_arg() {
  p('fixture.dart:65:6 flow_method_arg');
  final u = 30;
  final a = source();
  final b = 20;
  final o = Fx();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_receiver() {
  p('fixture.dart:76:6 flow_method_receiver');
  final u = 30;
  final a = 10;
  final b = source();
  final o = Fx();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:87:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final o = Fx();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg': flow_method_arg, 'flow_method_receiver': flow_method_receiver, 'ctrl_1': ctrl_1};
