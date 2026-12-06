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

class Fn {
  int? _n;
  int? get n {
    p('fixture.dart:39:12 Fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:43:7 Fn.n');
    _n = x;
  }
}

void flow_kept() {
  p('fixture.dart:49:6 flow_kept');
  final c = 30;
  final u = 40;
  final a = source();
  final b = 20;
  final o = Fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_null_setter() {
  p('fixture.dart:62:6 flow_null_setter');
  final c = 30;
  final u = 40;
  final a = 10;
  final b = source();
  final o = Fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_cond() {
  p('fixture.dart:75:6 flow_cond');
  final c = source();
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void ctrl_1() {
  p('fixture.dart:88:6 ctrl_1');
  final c = 30;
  final u = source();
  final a = 10;
  final b = 20;
  final o = Fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept': flow_kept, 'flow_null_setter': flow_null_setter, 'flow_cond': flow_cond, 'ctrl_1': ctrl_1};
