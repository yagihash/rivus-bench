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
  // prefix.name where the prefix is a variable and where it is a class (a static getter).
  final b = mk();
  final x = b.v;
  final y = Box.sg;
  if (d()) {
    final z = b.w;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:93:11 Fxflow_prefixed_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:97:7 Fxflow_prefixed_field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:101:18 Fxflow_prefixed_field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:105:14 Fxflow_prefixed_field.s');
    _s = x;
  }
}

void flow_prefixed_field() {
  p('fixture.dart:111:6 flow_prefixed_field');
  final u = 40;
  final a = source();
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field.s;
  sink(x + y + z);
}

class Fxflow_prefixed_getter {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:131:11 Fxflow_prefixed_getter.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:135:7 Fxflow_prefixed_getter.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:139:18 Fxflow_prefixed_getter.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:143:14 Fxflow_prefixed_getter.s');
    _s = x;
  }
}

void flow_prefixed_getter() {
  p('fixture.dart:149:6 flow_prefixed_getter');
  final u = 40;
  final a = 10;
  final b = source();
  final c = 30;
  final o = Fxflow_prefixed_getter();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_getter.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_getter.s;
  sink(x + y + z);
}

class Fxflow_prefixed_static {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:169:11 Fxflow_prefixed_static.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:173:7 Fxflow_prefixed_static.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:177:18 Fxflow_prefixed_static.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:181:14 Fxflow_prefixed_static.s');
    _s = x;
  }
}

void flow_prefixed_static() {
  p('fixture.dart:187:6 flow_prefixed_static');
  final u = 40;
  final a = 10;
  final b = 20;
  final c = source();
  final o = Fxflow_prefixed_static();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_static.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_static.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field_string {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:207:14 Fxflow_prefixed_field_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:211:7 Fxflow_prefixed_field_string.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:215:21 Fxflow_prefixed_field_string.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:219:14 Fxflow_prefixed_field_string.s');
    _s = x;
  }
}

void flow_prefixed_field_string() {
  p('fixture.dart:225:6 flow_prefixed_field_string');
  final u = "c40";
  final a = sourceString();
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string.s;
  sinkString(x + y + z);
}

class Fxflow_prefixed_getter_string {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:245:14 Fxflow_prefixed_getter_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:249:7 Fxflow_prefixed_getter_string.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:253:21 Fxflow_prefixed_getter_string.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:257:14 Fxflow_prefixed_getter_string.s');
    _s = x;
  }
}

void flow_prefixed_getter_string() {
  p('fixture.dart:263:6 flow_prefixed_getter_string');
  final u = "c40";
  final a = "c10";
  final b = sourceString();
  final c = "c30";
  final o = Fxflow_prefixed_getter_string();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_getter_string.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_getter_string.s;
  sinkString(x + y + z);
}

class Fxflow_prefixed_static_string {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:283:14 Fxflow_prefixed_static_string.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:287:7 Fxflow_prefixed_static_string.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:291:21 Fxflow_prefixed_static_string.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:295:14 Fxflow_prefixed_static_string.s');
    _s = x;
  }
}

void flow_prefixed_static_string() {
  p('fixture.dart:301:6 flow_prefixed_static_string');
  final u = "c40";
  final a = "c10";
  final b = "c20";
  final c = sourceString();
  final o = Fxflow_prefixed_static_string();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_static_string.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_static_string.s;
  sinkString(x + y + z);
}

class Fxctrl_1 {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:321:11 Fxctrl_1.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Fxctrl_1.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:329:18 Fxctrl_1.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:333:14 Fxctrl_1.s');
    _s = x;
  }
}

void ctrl_1() {
  p('fixture.dart:339:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1();
  o.f = a;
  o.v = b;
  Fxctrl_1.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1.s;
  sink(x + y + z);
}

class Fxctrl_2 {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:359:14 Fxctrl_2.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:363:7 Fxctrl_2.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:367:21 Fxctrl_2.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:371:14 Fxctrl_2.s');
    _s = x;
  }
}

void ctrl_2() {
  p('fixture.dart:377:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2();
  o.f = a;
  o.v = b;
  Fxctrl_2.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2.s;
  sinkString(x + y + z);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field': flow_prefixed_field, 'flow_prefixed_getter': flow_prefixed_getter, 'flow_prefixed_static': flow_prefixed_static, 'flow_prefixed_field_string': flow_prefixed_field_string, 'flow_prefixed_getter_string': flow_prefixed_getter_string, 'flow_prefixed_static_string': flow_prefixed_static_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
