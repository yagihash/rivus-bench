import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is  (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final b = Box();
  b.f = d() ? 6 : 3;
  t(2);
  b.f += 1;
  t(3);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fx {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fx? next;
  int get v {
    p('fixture.dart:27:11 Fx.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:31:7 Fx.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:35:8 Fx.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:39:7 Fx.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:43:7 Fx.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:47:7 Fx.call');
    return a;
  }
}

void flow_field_store() {
  p('fixture.dart:53:6 flow_field_store');
  final u = 20;
  final a = source();
  final o = Fx();
  o.f = a;
  final r = o.f;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:63:6 ctrl_1');
  final u = source();
  final a = 10;
  final o = Fx();
  o.f = a;
  final r = o.f;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_store': flow_field_store, 'ctrl_1': ctrl_1};
