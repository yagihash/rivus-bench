import 'package:rivus_bench_rt/rt.dart';

class Base {
  String who() {
    p('fixture.dart:4:10 Base.who');
    t(2);
    return 'base';
  }

  int pass(int v) {
    p('fixture.dart:10:7 Base.pass');
    return v;
  }
}

// A class between: super.who() in a mixin reaches the superclass of the application, not the on type.
class Mid extends Base {
  @override
  String who() {
    p('fixture.dart:19:10 Mid.who');
    t(6);
    return 'mid';
  }
}

// Each mixin calls super.who(): which who() that reaches depends on the order of the mixins.
mixin A on Base {
  String who() {
    p('fixture.dart:28:10 A.who');
    t(3);
    return super.who() + 'a';
  }

  int pass(int v) {
    p('fixture.dart:34:7 A.pass');
    return super.pass(v);
  }

  int get weight => 1; // @p 20-21 fixture.dart:39:11 A.weight
}

mixin B on Base {
  String who() {
    p('fixture.dart:43:10 B.who');
    t(4);
    return super.who() + 'b';
  }
}

// A mixin without an on clause: its members join the class that applies it.
mixin Tally {
  int n = 0;

  int bump(int by) {
    p('fixture.dart:54:7 Tally.bump');
    n += by;
    t(5);
    return n;
  }
}

class Counter with Tally {}

class AB extends Base with A, B {}

class BA extends Base with B, A {}

class MA extends Mid with A {}

void fixture() {
  p('fixture.dart:70:6 fixture');
  t(1);
  // The last mixin applied is the first in the dispatch.
  Base x = AB();
  if (d()) {
    x = BA();
  }
  final s = x.who();
  final ma = MA();
  final m = ma.who();
  final q = x.pass(2);
  if (d()) {
    final w = AB().weight;
  }
  final c = Counter();
  c.bump(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg {
  int pass(int x) {
    p('fixture.dart:93:7 Passflow_mixin_method_arg.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg with Passflow_mixin_method_arg {}

void flow_mixin_method_arg() {
  p('fixture.dart:100:6 flow_mixin_method_arg');
  final a = source();
  final u = 20;
  final h = Hostflow_mixin_method_arg();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg_string {
  String pass(String x) {
    p('fixture.dart:110:10 Passflow_mixin_method_arg_string.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string with Passflow_mixin_method_arg_string {}

void flow_mixin_method_arg_string() {
  p('fixture.dart:117:6 flow_mixin_method_arg_string');
  final a = sourceString();
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passctrl_1 {
  int pass(int x) {
    p('fixture.dart:127:7 Passctrl_1.pass');
    return x;
  }
}
class Hostctrl_1 with Passctrl_1 {}

void ctrl_1() {
  p('fixture.dart:134:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = Hostctrl_1();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_2 {
  String pass(String x) {
    p('fixture.dart:144:10 Passctrl_2.pass');
    return x;
  }
}
class Hostctrl_2 with Passctrl_2 {}

void ctrl_2() {
  p('fixture.dart:151:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final h = Hostctrl_2();
  final r = h.pass(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg': flow_mixin_method_arg, 'flow_mixin_method_arg_string': flow_mixin_method_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
