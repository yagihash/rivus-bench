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

class Fxflow_method_arg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg? next;
  int get v {
    p('fixture.dart:39:11 Fxflow_method_arg.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:43:7 Fxflow_method_arg.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:47:8 Fxflow_method_arg.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:51:7 Fxflow_method_arg.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:55:7 Fxflow_method_arg.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:59:7 Fxflow_method_arg.call');
    return a;
  }
}

void flow_method_arg() {
  p('fixture.dart:65:6 flow_method_arg');
  final u = 30;
  final a = source();
  final b = 20;
  final o = Fxflow_method_arg();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_receiver {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_receiver? next;
  int get v {
    p('fixture.dart:81:11 Fxflow_method_receiver.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:85:7 Fxflow_method_receiver.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:89:8 Fxflow_method_receiver.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:93:7 Fxflow_method_receiver.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:97:7 Fxflow_method_receiver.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:101:7 Fxflow_method_receiver.call');
    return a;
  }
}

void flow_method_receiver() {
  p('fixture.dart:107:6 flow_method_receiver');
  final u = 30;
  final a = 10;
  final b = source();
  final o = Fxflow_method_receiver();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string? next;
  String get v {
    p('fixture.dart:123:14 Fxflow_method_arg_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:127:7 Fxflow_method_arg_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:131:8 Fxflow_method_arg_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:135:10 Fxflow_method_arg_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:139:10 Fxflow_method_arg_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:143:10 Fxflow_method_arg_string.call');
    return a;
  }
}

void flow_method_arg_string() {
  p('fixture.dart:149:6 flow_method_arg_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final o = Fxflow_method_arg_string();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxflow_method_receiver_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_receiver_string? next;
  String get v {
    p('fixture.dart:165:14 Fxflow_method_receiver_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:169:7 Fxflow_method_receiver_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:173:8 Fxflow_method_receiver_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:177:10 Fxflow_method_receiver_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:181:10 Fxflow_method_receiver_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:185:10 Fxflow_method_receiver_string.call');
    return a;
  }
}

void flow_method_receiver_string() {
  p('fixture.dart:191:6 flow_method_receiver_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final o = Fxflow_method_receiver_string();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:207:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:211:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:215:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:219:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:223:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:227:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:233:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final o = Fxctrl_1();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:249:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:253:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:257:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:261:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:265:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:269:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:275:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg': flow_method_arg, 'flow_method_receiver': flow_method_receiver, 'flow_method_arg_string': flow_method_arg_string, 'flow_method_receiver_string': flow_method_receiver_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
