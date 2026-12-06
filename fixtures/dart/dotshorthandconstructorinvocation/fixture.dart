import 'package:rivus_bench_rt/rt.dart';

enum Level { low, high }

class Cfg {
  final int n;

  Cfg(this.n) {
    p('fixture.dart:8:3 Cfg.new');
    t(2);
  }

  Cfg.named(this.n) {
    p('fixture.dart:13:7 Cfg.named');
    t(3);
  }

  static Cfg make(int n) {
    p('fixture.dart:18:14 Cfg.make');
    t(4);
    return Cfg(n);
  }

  static Cfg get std {
    p('fixture.dart:24:18 Cfg.std');
    t(5);
    return Cfg(0);
  }
}

int pick(Level l) {
  p('fixture.dart:31:5 pick');
  if (l == Level.high) {
    t(6);
  } else {
    t(7);
  }
  return 0;
}

void fixture() {
  p('fixture.dart:41:6 fixture');
  t(1);
  // .new() and .named() are constructors of the context type.
  final Cfg a = .new(1);
  final Cfg b = .named(2);
  if (d()) {
    final Cfg c = .named(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_new_arg_field {
  final int n;
  Dshflow_new_arg_field(this.n);
}

void flow_new_arg_field() {
  p('fixture.dart:60:6 flow_new_arg_field');
  final a = source();
  final u = 20;
  final Dshflow_new_arg_field b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field_string {
  final String n;
  Dshflow_new_arg_field_string(this.n);
}

void flow_new_arg_field_string() {
  p('fixture.dart:73:6 flow_new_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final Dshflow_new_arg_field_string b = .new(a);
  sinkString(b.n);
}

class Dshctrl_1 {
  final int n;
  Dshctrl_1(this.n);
}

void ctrl_1() {
  p('fixture.dart:86:6 ctrl_1');
  final a = 10;
  final u = source();
  final Dshctrl_1 b = .new(a);
  sink(b.n);
}

class Dshctrl_2 {
  final String n;
  Dshctrl_2(this.n);
}

void ctrl_2() {
  p('fixture.dart:99:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final Dshctrl_2 b = .new(a);
  sinkString(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_new_arg_field': flow_new_arg_field, 'flow_new_arg_field_string': flow_new_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
