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
  // The type of the context gives the class: .make() is Cfg.make().
  final Cfg a = .make(1);
  if (d()) {
    final Cfg b = .make(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call {
  final int n;
  Dshflow_static_call(this.n);
  static Dshflow_static_call make(int n) {
    p('fixture.dart:57:30 Dshflow_static_call.make');
    final r = Dshflow_static_call(n);
    return r;
  }
}

void flow_static_call() {
  p('fixture.dart:64:6 flow_static_call');
  final a = source();
  final u = 20;
  final Dshflow_static_call b = .make(a);
  sink(b.n);
}

class Dshflow_static_call_string {
  final String n;
  Dshflow_static_call_string(this.n);
  static Dshflow_static_call_string make(String n) {
    p('fixture.dart:75:37 Dshflow_static_call_string.make');
    final r = Dshflow_static_call_string(n);
    return r;
  }
}

void flow_static_call_string() {
  p('fixture.dart:82:6 flow_static_call_string');
  final a = sourceString();
  final u = "c20";
  final Dshflow_static_call_string b = .make(a);
  sinkString(b.n);
}

class Dshctrl_1 {
  final int n;
  Dshctrl_1(this.n);
  static Dshctrl_1 make(int n) {
    p('fixture.dart:93:20 Dshctrl_1.make');
    final r = Dshctrl_1(n);
    return r;
  }
}

void ctrl_1() {
  p('fixture.dart:100:6 ctrl_1');
  final a = 10;
  final u = source();
  final Dshctrl_1 b = .make(a);
  sink(b.n);
}

class Dshctrl_2 {
  final String n;
  Dshctrl_2(this.n);
  static Dshctrl_2 make(String n) {
    p('fixture.dart:111:20 Dshctrl_2.make');
    final r = Dshctrl_2(n);
    return r;
  }
}

void ctrl_2() {
  p('fixture.dart:118:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final Dshctrl_2 b = .make(a);
  sinkString(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call': flow_static_call, 'flow_static_call_string': flow_static_call_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
