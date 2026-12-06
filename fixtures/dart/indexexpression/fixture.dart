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
  // [] reads and []= writes call the operators; a compound assignment calls both; ?[] skips on null.
  final b = mk();
  final i = d() ? 1 : 0;
  final x = b[i];
  final a = arg();
  b[i] = a;
  if (d()) {
    b[i] += 1;
  }
  final Box? n = d() ? b : null;
  final y = n?[a];
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:95:16 Ixflow_store_load.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:99:17 Ixflow_store_load.[]=');
    _v = x;
  }
}

void flow_store_load() {
  p('fixture.dart:105:6 flow_store_load');
  final a = source();
  final u = 20;
  final b = Ixflow_store_load();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load_string {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:117:19 Ixflow_store_load_string.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:121:17 Ixflow_store_load_string.[]=');
    _v = x;
  }
}

void flow_store_load_string() {
  p('fixture.dart:127:6 flow_store_load_string');
  final a = sourceString();
  final u = "c20";
  final b = Ixflow_store_load_string();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_1 {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:139:16 Ixctrl_1.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:143:17 Ixctrl_1.[]=');
    _v = x;
  }
}

void ctrl_1() {
  p('fixture.dart:149:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Ixctrl_1();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_2 {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:161:19 Ixctrl_2.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:165:17 Ixctrl_2.[]=');
    _v = x;
  }
}

void ctrl_2() {
  p('fixture.dart:171:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final b = Ixctrl_2();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load': flow_store_load, 'flow_store_load_string': flow_store_load_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
