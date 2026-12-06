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

class Fxflow_field_store {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store? next;
  int get v {
    p('fixture.dart:27:11 Fxflow_field_store.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:31:7 Fxflow_field_store.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:35:8 Fxflow_field_store.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:39:7 Fxflow_field_store.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:43:7 Fxflow_field_store.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:47:7 Fxflow_field_store.call');
    return a;
  }
}

void flow_field_store() {
  p('fixture.dart:53:6 flow_field_store');
  final u = 20;
  final a = source();
  final o = Fxflow_field_store();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxflow_field_store_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_field_store_string? next;
  String get v {
    p('fixture.dart:68:14 Fxflow_field_store_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:72:7 Fxflow_field_store_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:76:8 Fxflow_field_store_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:80:10 Fxflow_field_store_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:84:10 Fxflow_field_store_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:88:10 Fxflow_field_store_string.call');
    return a;
  }
}

void flow_field_store_string() {
  p('fixture.dart:94:6 flow_field_store_string');
  final u = "c20";
  final a = sourceString();
  final o = Fxflow_field_store_string();
  o.f = a;
  final r = o.f;
  sinkString(r);
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:109:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:113:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:117:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:121:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:125:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:129:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:135:6 ctrl_1');
  final u = source();
  final a = 10;
  final o = Fxctrl_1();
  o.f = a;
  final r = o.f;
  sink(r);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:150:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:154:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:158:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:162:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:166:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:170:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:176:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final o = Fxctrl_2();
  o.f = a;
  final r = o.f;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_store': flow_field_store, 'flow_field_store_string': flow_field_store_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
