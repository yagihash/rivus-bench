import 'package:rivus_bench_rt/rt.dart';

class Base {
  int v = 1;

  Base() {
    p('fixture.dart:6:3 Base');
    t(2);
  }

  int m() {
    p('fixture.dart:11:7 Base.m');
    t(3);
    return v;
  }

  int get g {
    p('fixture.dart:17:11 Base.g');
    t(4);
    return v;
  }
}

class Sub extends Base {
  int w = 2;

  Sub() {
    p('fixture.dart:27:3 Sub');
    t(5);
  }

  @override
  int m() {
    p('fixture.dart:33:7 Sub.m');
    t(6);
    this.w = 3;
    return this.other() + w;
  }

  int other() {
    p('fixture.dart:40:7 Sub.other');
    t(7);
    return this.w;
  }

  Sub self() {
    p('fixture.dart:46:7 Sub.self');
    t(8);
    return this;
  }
}

void fixture() {
  p('fixture.dart:53:6 fixture');
  t(1);
  final s = Sub();
  if (d()) {
    s.m();
  }
  final r = s.self();
  r.other();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain {
  int v = 0;
  Cellflow_this_field_chain put(int x) {
    p('fixture.dart:69:29 Cellflow_this_field_chain.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain() {
  p('fixture.dart:76:6 flow_this_field_chain');
  final a = source();
  final u = 20;
  final c = Cellflow_this_field_chain();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain_string {
  String v = "";
  Cellflow_this_field_chain_string put(String x) {
    p('fixture.dart:88:36 Cellflow_this_field_chain_string.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain_string() {
  p('fixture.dart:95:6 flow_this_field_chain_string');
  final a = sourceString();
  final u = "c20";
  final c = Cellflow_this_field_chain_string();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_1 {
  int v = 0;
  Cellctrl_1 put(int x) {
    p('fixture.dart:107:14 Cellctrl_1.put');
    this.v = x;
    return this;
  }
}

void ctrl_1() {
  p('fixture.dart:114:6 ctrl_1');
  final a = 10;
  final u = source();
  final c = Cellctrl_1();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_2 {
  String v = "";
  Cellctrl_2 put(String x) {
    p('fixture.dart:126:14 Cellctrl_2.put');
    this.v = x;
    return this;
  }
}

void ctrl_2() {
  p('fixture.dart:133:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final c = Cellctrl_2();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain': flow_this_field_chain, 'flow_this_field_chain_string': flow_this_field_chain_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
