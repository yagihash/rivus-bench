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
  // A getter on an expression, one with a block body and one with =>.
  final x = mk().v;
  final y = d() ? mk().w : 0;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field {
  final int _v;
  Gxflow_getter_field(this._v);
  int get v {
    p('fixture.dart:88:11 Gxflow_getter_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:92:11 Gxflow_getter_field.w');
    return _v + _v;
  }
}

void flow_getter_field() {
  p('fixture.dart:98:6 flow_getter_field');
  final u = 30;
  final a = source();
  final b = 20;
  final x = Gxflow_getter_field(a).v;
  final y = Gxflow_getter_field(b).w;
  sink(x + y);
}

class Gxflow_getter_result {
  final int _v;
  Gxflow_getter_result(this._v);
  int get v {
    p('fixture.dart:111:11 Gxflow_getter_result.v');
    return _v;
  }
  int get w {
    p('fixture.dart:115:11 Gxflow_getter_result.w');
    return _v + _v;
  }
}

void flow_getter_result() {
  p('fixture.dart:121:6 flow_getter_result');
  final u = 30;
  final a = 10;
  final b = source();
  final x = Gxflow_getter_result(a).v;
  final y = Gxflow_getter_result(b).w;
  sink(x + y);
}

class Gxflow_getter_field_string {
  final String _v;
  Gxflow_getter_field_string(this._v);
  String get v {
    p('fixture.dart:134:14 Gxflow_getter_field_string.v');
    return _v;
  }
  String get w {
    p('fixture.dart:138:14 Gxflow_getter_field_string.w');
    return _v + _v;
  }
}

void flow_getter_field_string() {
  p('fixture.dart:144:6 flow_getter_field_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final x = Gxflow_getter_field_string(a).v;
  final y = Gxflow_getter_field_string(b).w;
  sinkString(x + y);
}

class Gxflow_getter_result_string {
  final String _v;
  Gxflow_getter_result_string(this._v);
  String get v {
    p('fixture.dart:157:14 Gxflow_getter_result_string.v');
    return _v;
  }
  String get w {
    p('fixture.dart:161:14 Gxflow_getter_result_string.w');
    return _v + _v;
  }
}

void flow_getter_result_string() {
  p('fixture.dart:167:6 flow_getter_result_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final x = Gxflow_getter_result_string(a).v;
  final y = Gxflow_getter_result_string(b).w;
  sinkString(x + y);
}

class Gxctrl_1 {
  final int _v;
  Gxctrl_1(this._v);
  int get v {
    p('fixture.dart:180:11 Gxctrl_1.v');
    return _v;
  }
  int get w {
    p('fixture.dart:184:11 Gxctrl_1.w');
    return _v + _v;
  }
}

void ctrl_1() {
  p('fixture.dart:190:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final x = Gxctrl_1(a).v;
  final y = Gxctrl_1(b).w;
  sink(x + y);
}

class Gxctrl_2 {
  final String _v;
  Gxctrl_2(this._v);
  String get v {
    p('fixture.dart:203:14 Gxctrl_2.v');
    return _v;
  }
  String get w {
    p('fixture.dart:207:14 Gxctrl_2.w');
    return _v + _v;
  }
}

void ctrl_2() {
  p('fixture.dart:213:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2(a).v;
  final y = Gxctrl_2(b).w;
  sinkString(x + y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field': flow_getter_field, 'flow_getter_result': flow_getter_result, 'flow_getter_field_string': flow_getter_field_string, 'flow_getter_result_string': flow_getter_result_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
