import 'package:rivus_bench_rt/rt.dart';

mixin First {
  int pass(int v) {
    p('fixture.dart:4:7 First.pass');
    return v;
  }
}

// The last mixin of a with clause runs first and reaches the one before it through super.
mixin Second on First {
  int pass(int v) {
    p('fixture.dart:12:7 Second.pass');
    return super.pass(v);
  }
}

class Host with First, Second {}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  final h = Host();
  final r = h.pass(2);
  t(2);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice {
  int pass(int v) {
    p('fixture.dart:31:7 Fiflow_mixin_twice.pass');
    return v;
  }
}

mixin Seflow_mixin_twice on Fiflow_mixin_twice {
  int pass(int v) {
    p('fixture.dart:38:7 Seflow_mixin_twice.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice with Fiflow_mixin_twice, Seflow_mixin_twice {}

void flow_mixin_twice() {
  p('fixture.dart:46:6 flow_mixin_twice');
  final a = source();
  final u = 20;
  final h = Htflow_mixin_twice();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice_string {
  String pass(String v) {
    p('fixture.dart:56:10 Fiflow_mixin_twice_string.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string on Fiflow_mixin_twice_string {
  String pass(String v) {
    p('fixture.dart:63:10 Seflow_mixin_twice_string.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string with Fiflow_mixin_twice_string, Seflow_mixin_twice_string {}

void flow_mixin_twice_string() {
  p('fixture.dart:71:6 flow_mixin_twice_string');
  final a = sourceString();
  final u = "c20";
  final h = Htflow_mixin_twice_string();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fictrl_1 {
  int pass(int v) {
    p('fixture.dart:81:7 Fictrl_1.pass');
    return v;
  }
}

mixin Sectrl_1 on Fictrl_1 {
  int pass(int v) {
    p('fixture.dart:88:7 Sectrl_1.pass');
    return super.pass(v);
  }
}

class Htctrl_1 with Fictrl_1, Sectrl_1 {}

void ctrl_1() {
  p('fixture.dart:96:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = Htctrl_1();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_2 {
  String pass(String v) {
    p('fixture.dart:106:10 Fictrl_2.pass');
    return v;
  }
}

mixin Sectrl_2 on Fictrl_2 {
  String pass(String v) {
    p('fixture.dart:113:10 Sectrl_2.pass');
    return super.pass(v);
  }
}

class Htctrl_2 with Fictrl_2, Sectrl_2 {}

void ctrl_2() {
  p('fixture.dart:121:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final h = Htctrl_2();
  final r = h.pass(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice': flow_mixin_twice, 'flow_mixin_twice_string': flow_mixin_twice_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
