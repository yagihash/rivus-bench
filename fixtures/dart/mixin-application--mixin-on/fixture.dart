import 'package:rivus_bench_rt/rt.dart';

class Base {
  int core(int v) {
    p('fixture.dart:4:7 Base.core');
    return v;
  }
}

// The members of the on type are reachable through this in the mixin.
mixin Reach on Base {
  int reach(int v) {
    p('fixture.dart:12:7 Reach.reach');
    return core(v);
  }
}

class Host extends Base with Reach {}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  final h = Host();
  final r = h.reach(2);
  t(2);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on {
  int core(int v) {
    p('fixture.dart:31:7 Boflow_mixin_on.core');
    return v;
  }
}

mixin Rcflow_mixin_on on Boflow_mixin_on {
  int reach(int v) {
    p('fixture.dart:38:7 Rcflow_mixin_on.reach');
    return core(v);
  }
}

class Hoflow_mixin_on extends Boflow_mixin_on with Rcflow_mixin_on {}

void flow_mixin_on() {
  p('fixture.dart:46:6 flow_mixin_on');
  final a = source();
  final u = 20;
  final h = Hoflow_mixin_on();
  final r = h.reach(a);
  sink(r);
}

class Boflow_mixin_on_string {
  String core(String v) {
    p('fixture.dart:56:10 Boflow_mixin_on_string.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string on Boflow_mixin_on_string {
  String reach(String v) {
    p('fixture.dart:63:10 Rcflow_mixin_on_string.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string extends Boflow_mixin_on_string with Rcflow_mixin_on_string {}

void flow_mixin_on_string() {
  p('fixture.dart:71:6 flow_mixin_on_string');
  final a = sourceString();
  final u = "c20";
  final h = Hoflow_mixin_on_string();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_1 {
  int core(int v) {
    p('fixture.dart:81:7 Boctrl_1.core');
    return v;
  }
}

mixin Rcctrl_1 on Boctrl_1 {
  int reach(int v) {
    p('fixture.dart:88:7 Rcctrl_1.reach');
    return core(v);
  }
}

class Hoctrl_1 extends Boctrl_1 with Rcctrl_1 {}

void ctrl_1() {
  p('fixture.dart:96:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = Hoctrl_1();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_2 {
  String core(String v) {
    p('fixture.dart:106:10 Boctrl_2.core');
    return v;
  }
}

mixin Rcctrl_2 on Boctrl_2 {
  String reach(String v) {
    p('fixture.dart:113:10 Rcctrl_2.reach');
    return core(v);
  }
}

class Hoctrl_2 extends Boctrl_2 with Rcctrl_2 {}

void ctrl_2() {
  p('fixture.dart:121:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final h = Hoctrl_2();
  final r = h.reach(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on': flow_mixin_on, 'flow_mixin_on_string': flow_mixin_on_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
