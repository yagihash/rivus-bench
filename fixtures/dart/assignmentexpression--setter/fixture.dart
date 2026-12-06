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
  // A setter is called by =, by a compound assignment (its getter too).
  final b = mk();
  final a = arg();
  b.v = a;
  if (d()) {
    b.v += 2;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg? next;
  int get v {
    p('fixture.dart:94:11 Fxflow_setter_arg.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:98:7 Fxflow_setter_arg.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:102:8 Fxflow_setter_arg.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:106:7 Fxflow_setter_arg.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:110:7 Fxflow_setter_arg.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:114:7 Fxflow_setter_arg.call');
    return a;
  }
}

void flow_setter_arg() {
  p('fixture.dart:120:6 flow_setter_arg');
  final u = 30;
  final a = source();
  final b = 20;
  final o = Fxflow_setter_arg();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_compound_operand {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_compound_operand? next;
  int get v {
    p('fixture.dart:137:11 Fxflow_compound_operand.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:141:7 Fxflow_compound_operand.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:145:8 Fxflow_compound_operand.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:149:7 Fxflow_compound_operand.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:153:7 Fxflow_compound_operand.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:157:7 Fxflow_compound_operand.call');
    return a;
  }
}

void flow_compound_operand() {
  p('fixture.dart:163:6 flow_compound_operand');
  final u = 30;
  final a = 10;
  final b = source();
  final o = Fxflow_compound_operand();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string? next;
  String get v {
    p('fixture.dart:180:14 Fxflow_setter_arg_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:184:7 Fxflow_setter_arg_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:188:8 Fxflow_setter_arg_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:192:10 Fxflow_setter_arg_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:196:10 Fxflow_setter_arg_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:200:10 Fxflow_setter_arg_string.call');
    return a;
  }
}

void flow_setter_arg_string() {
  p('fixture.dart:206:6 flow_setter_arg_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final o = Fxflow_setter_arg_string();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxflow_compound_operand_string {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_compound_operand_string? next;
  String get v {
    p('fixture.dart:223:14 Fxflow_compound_operand_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:227:7 Fxflow_compound_operand_string.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:231:8 Fxflow_compound_operand_string.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:235:10 Fxflow_compound_operand_string.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:239:10 Fxflow_compound_operand_string.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:243:10 Fxflow_compound_operand_string.call');
    return a;
  }
}

void flow_compound_operand_string() {
  p('fixture.dart:249:6 flow_compound_operand_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final o = Fxflow_compound_operand_string();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxctrl_1 {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1? next;
  int get v {
    p('fixture.dart:266:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:270:7 Fxctrl_1.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:274:8 Fxctrl_1.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:278:7 Fxctrl_1.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:282:7 Fxctrl_1.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:286:7 Fxctrl_1.call');
    return a;
  }
}

void ctrl_1() {
  p('fixture.dart:292:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final o = Fxctrl_1();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_2 {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2? next;
  String get v {
    p('fixture.dart:309:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:313:7 Fxctrl_2.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:317:8 Fxctrl_2.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:321:10 Fxctrl_2.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:325:10 Fxctrl_2.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:329:10 Fxctrl_2.call');
    return a;
  }
}

void ctrl_2() {
  p('fixture.dart:335:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg': flow_setter_arg, 'flow_compound_operand': flow_compound_operand, 'flow_setter_arg_string': flow_setter_arg_string, 'flow_compound_operand_string': flow_compound_operand_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
