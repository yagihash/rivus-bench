import 'package:rivus_bench_rt/rt.dart';

// A class whose members are reached through every form of member access: the getter, the
// setter, the operators and call() are called by the runtime, not written as calls.
class Box {
  int _v = 1;
  Box? next;

  Box();

  int get v {
    p('fixture.dart:11:11 Box.v');
    t(2);
    return _v;
  }

  set v(int x) {
    p('fixture.dart:17:7 Box.v');
    t(3);
    _v = x;
  }

  int get w => _v + 1; // @p 15-21 fixture.dart:23:11 Box.w

  static int get sg {
    p('fixture.dart:25:18 Box.sg');
    t(4);
    return 7;
  }

  int m(int a) {
    p('fixture.dart:31:7 Box.m');
    t(5);
    return a;
  }

  Box operator +(int by) {
    p('fixture.dart:37:16 Box.+');
    t(6);
    return Box().._v = _v + by;
  }

  int operator [](int i) {
    p('fixture.dart:43:16 Box.[]');
    t(7);
    return _v + i;
  }

  void operator []=(int i, int x) {
    p('fixture.dart:49:17 Box.[]=');
    t(8);
    _v = x;
  }

  int call(int x) {
    p('fixture.dart:55:7 Box.call');
    t(10);
    return x + _v;
  }
}

Box mk() {
  p('fixture.dart:62:5 mk');
  t(11);
  return Box();
}

int arg() {
  p('fixture.dart:68:5 arg');
  t(12);
  return 1;
}

void fixture() {
  p('fixture.dart:74:6 fixture');
  t(1);
  // A method, a setter and an index section on one receiver; ?.. skips all sections on null.
  final a = arg();
  final b = mk()
    ..m(1)
    ..v = a
    ..[0] = 2;
  final Box? n = d() ? b : null;
  n
    ?..m(a)
    ..v = 4;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fx {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fx? next;
  int get v {
    p('fixture.dart:97:11 Fx.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:101:7 Fx.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:105:8 Fx.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:109:7 Fx.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:113:7 Fx.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:117:7 Fx.call');
    return a;
  }
}

void flow_section_field() {
  p('fixture.dart:123:6 flow_section_field');
  final c = 40;
  final u = 50;
  final a = source();
  final b = 20;
  final w = 30;
  final o = Fx()
    ..f = a
    ..v = b;
  final Fx? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

void flow_section_setter() {
  p('fixture.dart:139:6 flow_section_setter');
  final c = 40;
  final u = 50;
  final a = 10;
  final b = source();
  final w = 30;
  final o = Fx()
    ..f = a
    ..v = b;
  final Fx? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

void flow_null_aware_section() {
  p('fixture.dart:155:6 flow_null_aware_section');
  final c = 40;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = source();
  final o = Fx()
    ..f = a
    ..v = b;
  final Fx? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

void flow_null_aware_cond() {
  p('fixture.dart:171:6 flow_null_aware_cond');
  final c = source();
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fx()
    ..f = a
    ..v = b;
  final Fx? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:187:6 ctrl_1');
  final c = 40;
  final u = source();
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fx()
    ..f = a
    ..v = b;
  final Fx? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field': flow_section_field, 'flow_section_setter': flow_section_setter, 'flow_null_aware_section': flow_null_aware_section, 'flow_null_aware_cond': flow_null_aware_cond, 'ctrl_1': ctrl_1};
