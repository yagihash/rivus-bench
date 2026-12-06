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

class Fxflow_section_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field? next;
  int get v {
    p('fixture.dart:97:11 Fxflow_section_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:101:7 Fxflow_section_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:105:8 Fxflow_section_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:109:7 Fxflow_section_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:113:7 Fxflow_section_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:117:7 Fxflow_section_field.call');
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
  final o = Fxflow_section_field()
    ..f = a
    ..v = b;
  final Fxflow_section_field? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_section_setter {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_setter? next;
  int get v {
    p('fixture.dart:144:11 Fxflow_section_setter.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:148:7 Fxflow_section_setter.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:152:8 Fxflow_section_setter.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:156:7 Fxflow_section_setter.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:160:7 Fxflow_section_setter.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:164:7 Fxflow_section_setter.call');
    return a;
  }
}

void flow_section_setter() {
  p('fixture.dart:170:6 flow_section_setter');
  final c = 40;
  final u = 50;
  final a = 10;
  final b = source();
  final w = 30;
  final o = Fxflow_section_setter()
    ..f = a
    ..v = b;
  final Fxflow_section_setter? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_null_aware_section {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_section? next;
  int get v {
    p('fixture.dart:191:11 Fxflow_null_aware_section.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:195:7 Fxflow_null_aware_section.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:199:8 Fxflow_null_aware_section.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:203:7 Fxflow_null_aware_section.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:207:7 Fxflow_null_aware_section.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:211:7 Fxflow_null_aware_section.call');
    return a;
  }
}

void flow_null_aware_section() {
  p('fixture.dart:217:6 flow_null_aware_section');
  final c = 40;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = source();
  final o = Fxflow_null_aware_section()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_section? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_null_aware_cond {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond? next;
  int get v {
    p('fixture.dart:238:11 Fxflow_null_aware_cond.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:242:7 Fxflow_null_aware_cond.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:246:8 Fxflow_null_aware_cond.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:250:7 Fxflow_null_aware_cond.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:254:7 Fxflow_null_aware_cond.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:258:7 Fxflow_null_aware_cond.call');
    return a;
  }
}

void flow_null_aware_cond() {
  p('fixture.dart:264:6 flow_null_aware_cond');
  final c = source();
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_section_field_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string? next;
  String get v {
    p('fixture.dart:285:14 Fxflow_section_field_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:289:7 Fxflow_section_field_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:293:8 Fxflow_section_field_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:297:10 Fxflow_section_field_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:301:10 Fxflow_section_field_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:305:10 Fxflow_section_field_string.call');
    return a;
  }
}

void flow_section_field_string() {
  p('fixture.dart:311:6 flow_section_field_string');
  final c = 40;
  final u = "c50";
  final a = sourceString();
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_section_setter_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_setter_string? next;
  String get v {
    p('fixture.dart:332:14 Fxflow_section_setter_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:336:7 Fxflow_section_setter_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:340:8 Fxflow_section_setter_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:344:10 Fxflow_section_setter_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:348:10 Fxflow_section_setter_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:352:10 Fxflow_section_setter_string.call');
    return a;
  }
}

void flow_section_setter_string() {
  p('fixture.dart:358:6 flow_section_setter_string');
  final c = 40;
  final u = "c50";
  final a = "c10";
  final b = sourceString();
  final w = "c30";
  final o = Fxflow_section_setter_string()
    ..f = a
    ..v = b;
  final Fxflow_section_setter_string? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_null_aware_section_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_null_aware_section_string? next;
  String get v {
    p('fixture.dart:379:14 Fxflow_null_aware_section_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:383:7 Fxflow_null_aware_section_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:387:8 Fxflow_null_aware_section_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:391:10 Fxflow_null_aware_section_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:395:10 Fxflow_null_aware_section_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:399:10 Fxflow_null_aware_section_string.call');
    return a;
  }
}

void flow_null_aware_section_string() {
  p('fixture.dart:405:6 flow_null_aware_section_string');
  final c = 40;
  final u = "c50";
  final a = "c10";
  final b = "c20";
  final w = sourceString();
  final o = Fxflow_null_aware_section_string()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_section_string? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxflow_null_aware_cond_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_null_aware_cond_string? next;
  String get v {
    p('fixture.dart:426:14 Fxflow_null_aware_cond_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:430:7 Fxflow_null_aware_cond_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:434:8 Fxflow_null_aware_cond_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:438:10 Fxflow_null_aware_cond_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:442:10 Fxflow_null_aware_cond_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:446:10 Fxflow_null_aware_cond_string.call');
    return a;
  }
}

void flow_null_aware_cond_string() {
  p('fixture.dart:452:6 flow_null_aware_cond_string');
  final c = source();
  final u = "c50";
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxflow_null_aware_cond_string()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond_string? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:473:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:477:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:481:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:485:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:489:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:493:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:499:6 ctrl_1');
  final c = 40;
  final u = source();
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1()
    ..f = a
    ..v = b;
  final Fxctrl_1? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:520:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:524:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:528:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:532:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:536:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:540:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:546:6 ctrl_2');
  final c = 40;
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2()
    ..f = a
    ..v = b;
  final Fxctrl_2? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field': flow_section_field, 'flow_section_setter': flow_section_setter, 'flow_null_aware_section': flow_null_aware_section, 'flow_null_aware_cond': flow_null_aware_cond, 'flow_section_field_string': flow_section_field_string, 'flow_section_setter_string': flow_section_setter_string, 'flow_null_aware_section_string': flow_null_aware_section_string, 'flow_null_aware_cond_string': flow_null_aware_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
