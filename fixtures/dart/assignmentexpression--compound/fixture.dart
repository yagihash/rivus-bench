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
  // x += 1 on an object calls its operator + and assigns the result.
  var b = mk();
  final a = arg();
  b += a;
  if (d()) {
    b += 2;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg {
  int v = 0;
  Cpflow_operator_arg operator +(int by) {
    p('fixture.dart:91:32 Cpflow_operator_arg.+');
    return Cpflow_operator_arg()..v = v + by;
  }
}

void flow_operator_arg() {
  p('fixture.dart:97:6 flow_operator_arg');
  final a = source();
  final u = 30;
  var b = Cpflow_operator_arg();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_self {
  int v = 0;
  Cpflow_operator_self operator +(int by) {
    p('fixture.dart:110:33 Cpflow_operator_self.+');
    return Cpflow_operator_self()..v = v + by;
  }
}

void flow_operator_self() {
  p('fixture.dart:116:6 flow_operator_self');
  final a = 10;
  final u = 30;
  var b = Cpflow_operator_self();
  b.v = source();
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_arg_string {
  String v = "";
  Cpflow_operator_arg_string operator +(String by) {
    p('fixture.dart:129:39 Cpflow_operator_arg_string.+');
    return Cpflow_operator_arg_string()..v = v + by;
  }
}

void flow_operator_arg_string() {
  p('fixture.dart:135:6 flow_operator_arg_string');
  final a = sourceString();
  final u = "c30";
  var b = Cpflow_operator_arg_string();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

class Cpflow_operator_self_string {
  String v = "";
  Cpflow_operator_self_string operator +(String by) {
    p('fixture.dart:148:40 Cpflow_operator_self_string.+');
    return Cpflow_operator_self_string()..v = v + by;
  }
}

void flow_operator_self_string() {
  p('fixture.dart:154:6 flow_operator_self_string');
  final a = "c10";
  final u = "c30";
  var b = Cpflow_operator_self_string();
  b.v = sourceString();
  b += a;
  final r = b.v;
  sinkString(r);
}

class Cpctrl_1 {
  int v = 0;
  Cpctrl_1 operator +(int by) {
    p('fixture.dart:167:21 Cpctrl_1.+');
    return Cpctrl_1()..v = v + by;
  }
}

void ctrl_1() {
  p('fixture.dart:173:6 ctrl_1');
  final a = 10;
  final u = source();
  var b = Cpctrl_1();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_2 {
  String v = "";
  Cpctrl_2 operator +(String by) {
    p('fixture.dart:186:21 Cpctrl_2.+');
    return Cpctrl_2()..v = v + by;
  }
}

void ctrl_2() {
  p('fixture.dart:192:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  var b = Cpctrl_2();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg': flow_operator_arg, 'flow_operator_self': flow_operator_self, 'flow_operator_arg_string': flow_operator_arg_string, 'flow_operator_self_string': flow_operator_self_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
