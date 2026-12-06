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
  final Box? b = d() ? mk() : null;
  final x = b?.v;
  final a = arg();
  final y = b?.next?.m(a);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field {
  final int _v;
  Gxflow_null_aware_field(this._v);
  int get v {
    p('fixture.dart:89:11 Gxflow_null_aware_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:93:11 Gxflow_null_aware_field.w');
    return _v + _v;
  }
}

void flow_null_aware_field() {
  p('fixture.dart:99:6 flow_null_aware_field');
  final c = 20;
  final u = 30;
  final a = source();
  final base = Gxflow_null_aware_field(a);
  final Gxflow_null_aware_field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond {
  final int _v;
  Gxflow_null_aware_cond(this._v);
  int get v {
    p('fixture.dart:113:11 Gxflow_null_aware_cond.v');
    return _v;
  }
  int get w {
    p('fixture.dart:117:11 Gxflow_null_aware_cond.w');
    return _v + _v;
  }
}

void flow_null_aware_cond() {
  p('fixture.dart:123:6 flow_null_aware_cond');
  final c = source();
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond(a);
  final Gxflow_null_aware_cond? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field_string {
  final String _v;
  Gxflow_null_aware_field_string(this._v);
  String get v {
    p('fixture.dart:137:14 Gxflow_null_aware_field_string.v');
    return _v;
  }
  String get w {
    p('fixture.dart:141:14 Gxflow_null_aware_field_string.w');
    return _v + _v;
  }
}

void flow_null_aware_field_string() {
  p('fixture.dart:147:6 flow_null_aware_field_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final base = Gxflow_null_aware_field_string(a);
  final Gxflow_null_aware_field_string? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxflow_null_aware_cond_string {
  final String _v;
  Gxflow_null_aware_cond_string(this._v);
  String get v {
    p('fixture.dart:161:14 Gxflow_null_aware_cond_string.v');
    return _v;
  }
  String get w {
    p('fixture.dart:165:14 Gxflow_null_aware_cond_string.w');
    return _v + _v;
  }
}

void flow_null_aware_cond_string() {
  p('fixture.dart:171:6 flow_null_aware_cond_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final base = Gxflow_null_aware_cond_string(a);
  final Gxflow_null_aware_cond_string? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_1 {
  final int _v;
  Gxctrl_1(this._v);
  int get v {
    p('fixture.dart:185:11 Gxctrl_1.v');
    return _v;
  }
  int get w {
    p('fixture.dart:189:11 Gxctrl_1.w');
    return _v + _v;
  }
}

void ctrl_1() {
  p('fixture.dart:195:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final base = Gxctrl_1(a);
  final Gxctrl_1? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_2 {
  final String _v;
  Gxctrl_2(this._v);
  String get v {
    p('fixture.dart:209:14 Gxctrl_2.v');
    return _v;
  }
  String get w {
    p('fixture.dart:213:14 Gxctrl_2.w');
    return _v + _v;
  }
}

void ctrl_2() {
  p('fixture.dart:219:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final base = Gxctrl_2(a);
  final Gxctrl_2? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field': flow_null_aware_field, 'flow_null_aware_cond': flow_null_aware_cond, 'flow_null_aware_field_string': flow_null_aware_field_string, 'flow_null_aware_cond_string': flow_null_aware_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
