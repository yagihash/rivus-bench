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
  // The setter side of a property access.
  final a = arg();
  mk().v = a;
  if (d()) {
    mk().v += 2;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get {
  int _v = 0;
  int get v {
    p('fixture.dart:90:11 Bxflow_set_get.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:94:7 Bxflow_set_get.v');
    _v = x;
  }
}

void flow_set_get() {
  p('fixture.dart:100:6 flow_set_get');
  final a = source();
  final u = 20;
  final b = Bxflow_set_get();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get_string {
  String _v = "";
  String get v {
    p('fixture.dart:112:14 Bxflow_set_get_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:116:7 Bxflow_set_get_string.v');
    _v = x;
  }
}

void flow_set_get_string() {
  p('fixture.dart:122:6 flow_set_get_string');
  final a = sourceString();
  final u = "c20";
  final b = Bxflow_set_get_string();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_1 {
  int _v = 0;
  int get v {
    p('fixture.dart:134:11 Bxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:138:7 Bxctrl_1.v');
    _v = x;
  }
}

void ctrl_1() {
  p('fixture.dart:144:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Bxctrl_1();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_2 {
  String _v = "";
  String get v {
    p('fixture.dart:156:14 Bxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:160:7 Bxctrl_2.v');
    _v = x;
  }
}

void ctrl_2() {
  p('fixture.dart:166:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final b = Bxctrl_2();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get': flow_set_get, 'flow_set_get_string': flow_set_get_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
