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
  // The arguments are not evaluated when the receiver is null.
  final Box? b = d() ? mk() : null;
  final a = arg();
  final r = b?.m(a);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_arg? next;
  int get v {
    p('fixture.dart:91:11 Fxflow_null_aware_arg.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:95:7 Fxflow_null_aware_arg.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:99:8 Fxflow_null_aware_arg.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:103:7 Fxflow_null_aware_arg.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:107:7 Fxflow_null_aware_arg.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:111:7 Fxflow_null_aware_arg.call');
    return a;
  }
}

void flow_null_aware_arg() {
  p('fixture.dart:117:6 flow_null_aware_arg');
  final c = 20;
  final u = 30;
  final a = source();
  final base = Fxflow_null_aware_arg();
  final Fxflow_null_aware_arg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond? next;
  int get v {
    p('fixture.dart:133:11 Fxflow_null_aware_cond.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:137:7 Fxflow_null_aware_cond.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:141:8 Fxflow_null_aware_cond.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:145:7 Fxflow_null_aware_cond.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:149:7 Fxflow_null_aware_cond.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:153:7 Fxflow_null_aware_cond.call');
    return a;
  }
}

void flow_null_aware_cond() {
  p('fixture.dart:159:6 flow_null_aware_cond');
  final c = source();
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond();
  final Fxflow_null_aware_cond? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_null_aware_arg_string? next;
  String get v {
    p('fixture.dart:175:14 Fxflow_null_aware_arg_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:179:7 Fxflow_null_aware_arg_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:183:8 Fxflow_null_aware_arg_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:187:10 Fxflow_null_aware_arg_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:191:10 Fxflow_null_aware_arg_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:195:10 Fxflow_null_aware_arg_string.call');
    return a;
  }
}

void flow_null_aware_arg_string() {
  p('fixture.dart:201:6 flow_null_aware_arg_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final base = Fxflow_null_aware_arg_string();
  final Fxflow_null_aware_arg_string? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxflow_null_aware_cond_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_null_aware_cond_string? next;
  String get v {
    p('fixture.dart:217:14 Fxflow_null_aware_cond_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:221:7 Fxflow_null_aware_cond_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:225:8 Fxflow_null_aware_cond_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:229:10 Fxflow_null_aware_cond_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:233:10 Fxflow_null_aware_cond_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:237:10 Fxflow_null_aware_cond_string.call');
    return a;
  }
}

void flow_null_aware_cond_string() {
  p('fixture.dart:243:6 flow_null_aware_cond_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final base = Fxflow_null_aware_cond_string();
  final Fxflow_null_aware_cond_string? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:259:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:263:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:267:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:271:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:275:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:279:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:285:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final base = Fxctrl_1();
  final Fxctrl_1? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:301:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:305:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:309:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:313:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:317:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:321:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:327:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final base = Fxctrl_2();
  final Fxctrl_2? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg': flow_null_aware_arg, 'flow_null_aware_cond': flow_null_aware_cond, 'flow_null_aware_arg_string': flow_null_aware_arg_string, 'flow_null_aware_cond_string': flow_null_aware_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
