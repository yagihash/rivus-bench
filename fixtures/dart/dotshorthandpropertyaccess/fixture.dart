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
  // .std is the static getter Cfg.std; .high is an enum value, read without a call.
  final Cfg a = d() ? .std : Cfg(1);
  pick(.high);
  pick(.low);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field {
  final int n;
  Dshflow_static_field(this.n);
  static Dshflow_static_field last = Dshflow_static_field(0);
}

void flow_static_field() {
  p('fixture.dart:59:6 flow_static_field');
  final a = source();
  final u = 20;
  Dshflow_static_field.last = Dshflow_static_field(a);
  final Dshflow_static_field b = .last;
  sink(b.n);
}

class Dshflow_static_field_string {
  final String n;
  Dshflow_static_field_string(this.n);
  static Dshflow_static_field_string last = Dshflow_static_field_string("");
}

void flow_static_field_string() {
  p('fixture.dart:74:6 flow_static_field_string');
  final a = sourceString();
  final u = "c20";
  Dshflow_static_field_string.last = Dshflow_static_field_string(a);
  final Dshflow_static_field_string b = .last;
  sinkString(b.n);
}

class Dshctrl_1 {
  final int n;
  Dshctrl_1(this.n);
  static Dshctrl_1 last = Dshctrl_1(0);
}

void ctrl_1() {
  p('fixture.dart:89:6 ctrl_1');
  final a = 10;
  final u = source();
  Dshctrl_1.last = Dshctrl_1(a);
  final Dshctrl_1 b = .last;
  sink(b.n);
}

class Dshctrl_2 {
  final String n;
  Dshctrl_2(this.n);
  static Dshctrl_2 last = Dshctrl_2("");
}

void ctrl_2() {
  p('fixture.dart:104:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  Dshctrl_2.last = Dshctrl_2(a);
  final Dshctrl_2 b = .last;
  sinkString(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field': flow_static_field, 'flow_static_field_string': flow_static_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
