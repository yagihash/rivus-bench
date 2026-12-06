import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is  (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
  int? _n;

  int? get n {
    p('fixture.dart:9:12 Box.n');
    t(5);
    return _n;
  }

  set n(int? x) {
    p('fixture.dart:15:7 Box.n');
    t(6);
    _n = x;
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  // o.n ??= x: the getter always runs; the setter (and the right operand) only when it gave null.
  final o = Box();
  if (d()) {
    o.n = 5;
  }
  o.n ??= (d() ? 6 : 7);
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept {
  int? _n;
  int? get n {
    p('fixture.dart:39:12 Fnflow_kept.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:43:7 Fnflow_kept.n');
    _n = x;
  }
}

void flow_kept() {
  p('fixture.dart:49:6 flow_kept');
  final c = 30;
  final u = 40;
  final a = source();
  final b = 20;
  final o = Fnflow_kept();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_null_setter {
  int? _n;
  int? get n {
    p('fixture.dart:64:12 Fnflow_null_setter.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:68:7 Fnflow_null_setter.n');
    _n = x;
  }
}

void flow_null_setter() {
  p('fixture.dart:74:6 flow_null_setter');
  final c = 30;
  final u = 40;
  final a = 10;
  final b = source();
  final o = Fnflow_null_setter();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond {
  int? _n;
  int? get n {
    p('fixture.dart:89:12 Fnflow_cond.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:93:7 Fnflow_cond.n');
    _n = x;
  }
}

void flow_cond() {
  p('fixture.dart:99:6 flow_cond');
  final c = source();
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept_string {
  String? _n;
  String? get n {
    p('fixture.dart:114:15 Fnflow_kept_string.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:118:7 Fnflow_kept_string.n');
    _n = x;
  }
}

void flow_kept_string() {
  p('fixture.dart:124:6 flow_kept_string');
  final c = 30;
  final u = "c40";
  final a = sourceString();
  final b = "c20";
  final o = Fnflow_kept_string();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnflow_null_setter_string {
  String? _n;
  String? get n {
    p('fixture.dart:139:15 Fnflow_null_setter_string.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:143:7 Fnflow_null_setter_string.n');
    _n = x;
  }
}

void flow_null_setter_string() {
  p('fixture.dart:149:6 flow_null_setter_string');
  final c = 30;
  final u = "c40";
  final a = "c10";
  final b = sourceString();
  final o = Fnflow_null_setter_string();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnflow_cond_string {
  String? _n;
  String? get n {
    p('fixture.dart:164:15 Fnflow_cond_string.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:168:7 Fnflow_cond_string.n');
    _n = x;
  }
}

void flow_cond_string() {
  p('fixture.dart:174:6 flow_cond_string');
  final c = source();
  final u = "c40";
  final a = "c10";
  final b = "c20";
  final o = Fnflow_cond_string();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_1 {
  int? _n;
  int? get n {
    p('fixture.dart:189:12 Fnctrl_1.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:193:7 Fnctrl_1.n');
    _n = x;
  }
}

void ctrl_1() {
  p('fixture.dart:199:6 ctrl_1');
  final c = 30;
  final u = source();
  final a = 10;
  final b = 20;
  final o = Fnctrl_1();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_2 {
  String? _n;
  String? get n {
    p('fixture.dart:214:15 Fnctrl_2.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:218:7 Fnctrl_2.n');
    _n = x;
  }
}

void ctrl_2() {
  p('fixture.dart:224:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept': flow_kept, 'flow_null_setter': flow_null_setter, 'flow_cond': flow_cond, 'flow_kept_string': flow_kept_string, 'flow_null_setter_string': flow_null_setter_string, 'flow_cond_string': flow_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
