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
  // An object where a function is expected is torn off at its call(); the function runs it.
  final b = mk();
  final int Function(int) f = b;
  final r = f(1);
  if (d()) {
    [1].forEach(f);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref? next;
  int get v {
    p('fixture.dart:94:11 Fxflow_call_through_ref.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:98:7 Fxflow_call_through_ref.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:102:8 Fxflow_call_through_ref.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:106:7 Fxflow_call_through_ref.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:110:7 Fxflow_call_through_ref.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:114:7 Fxflow_call_through_ref.call');
    return a;
  }
}

void flow_call_through_ref() {
  p('fixture.dart:120:6 flow_call_through_ref');
  final u = 20;
  final a = source();
  final o = Fxflow_call_through_ref();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string? next;
  String get v {
    p('fixture.dart:135:14 Fxflow_call_through_ref_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:139:7 Fxflow_call_through_ref_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:143:8 Fxflow_call_through_ref_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:147:10 Fxflow_call_through_ref_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:151:10 Fxflow_call_through_ref_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:155:10 Fxflow_call_through_ref_string.call');
    return a;
  }
}

void flow_call_through_ref_string() {
  p('fixture.dart:161:6 flow_call_through_ref_string');
  final u = "c20";
  final a = sourceString();
  final o = Fxflow_call_through_ref_string();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:176:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:180:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:184:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:188:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:192:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:196:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:202:6 ctrl_1');
  final u = source();
  final a = 10;
  final o = Fxctrl_1();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:217:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:221:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:225:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:229:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:233:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:237:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:243:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final o = Fxctrl_2();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref': flow_call_through_ref, 'flow_call_through_ref_string': flow_call_through_ref_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
