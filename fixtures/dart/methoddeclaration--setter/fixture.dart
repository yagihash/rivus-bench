import 'package:rivus_bench_rt/rt.dart';

class Box {
  int _n = 0;

  set n(int v) {
    p('fixture.dart:6:7 Box.n');
    t(2);
    _n = v;
  }

  int get n {
    p('fixture.dart:12:11 Box.n');
    t(3);
    return _n;
  }
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  final b = Box();
  b.n = 4;
  if (d()) {
    b.n = 5;
  }
  final x = b.n;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:35:7 Stflow_setter_arg_field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:39:11 Stflow_setter_arg_field.s');
    return _s;
  }
}

void flow_setter_arg_field() {
  p('fixture.dart:45:6 flow_setter_arg_field');
  final a = source();
  final u = 20;
  final o = Stflow_setter_arg_field();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1 {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:57:7 Stctrl_1.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:61:11 Stctrl_1.s');
    return _s;
  }
}

void ctrl_1() {
  p('fixture.dart:67:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Stctrl_1();
  o.s = a;
  final r = o.s;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field': flow_setter_arg_field, 'ctrl_1': ctrl_1};
