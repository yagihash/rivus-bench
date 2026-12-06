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

class AB = Base with A, B;
class BA = Base with B, A;
class MA = Mid with A;

void fixture() {
  p('fixture.dart:54:6 fixture');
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
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg {
  int pass(int v) {
    p('fixture.dart:75:7 Bsflow_alias_mixin_super_arg.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg on Bsflow_alias_mixin_super_arg {
  int pass(int v) {
    p('fixture.dart:81:7 Mxflow_alias_mixin_super_arg.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg = Bsflow_alias_mixin_super_arg with Mxflow_alias_mixin_super_arg;

void flow_alias_mixin_super_arg() {
  p('fixture.dart:88:6 flow_alias_mixin_super_arg');
  final a = source();
  final u = 20;
  final h = ABflow_alias_mixin_super_arg();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg_string {
  String pass(String v) {
    p('fixture.dart:98:10 Bsflow_alias_mixin_super_arg_string.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string on Bsflow_alias_mixin_super_arg_string {
  String pass(String v) {
    p('fixture.dart:104:10 Mxflow_alias_mixin_super_arg_string.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string = Bsflow_alias_mixin_super_arg_string with Mxflow_alias_mixin_super_arg_string;

void flow_alias_mixin_super_arg_string() {
  p('fixture.dart:111:6 flow_alias_mixin_super_arg_string');
  final a = sourceString();
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_1 {
  int pass(int v) {
    p('fixture.dart:121:7 Bsctrl_1.pass');
    return v;
  }
}
mixin Mxctrl_1 on Bsctrl_1 {
  int pass(int v) {
    p('fixture.dart:127:7 Mxctrl_1.pass');
    return super.pass(v);
  }
}
class ABctrl_1 = Bsctrl_1 with Mxctrl_1;

void ctrl_1() {
  p('fixture.dart:134:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = ABctrl_1();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_2 {
  String pass(String v) {
    p('fixture.dart:144:10 Bsctrl_2.pass');
    return v;
  }
}
mixin Mxctrl_2 on Bsctrl_2 {
  String pass(String v) {
    p('fixture.dart:150:10 Mxctrl_2.pass');
    return super.pass(v);
  }
}
class ABctrl_2 = Bsctrl_2 with Mxctrl_2;

void ctrl_2() {
  p('fixture.dart:157:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final h = ABctrl_2();
  final r = h.pass(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg': flow_alias_mixin_super_arg, 'flow_alias_mixin_super_arg_string': flow_alias_mixin_super_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
