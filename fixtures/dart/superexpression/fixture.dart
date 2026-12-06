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
    return super.m() + super.g;
  }
}

void fixture() {
  p('fixture.dart:40:6 fixture');
  t(1);
  final s = Sub();
  if (d()) {
    s.m();
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg {
  int pass(int x) {
    p('fixture.dart:53:7 Upflow_super_method_arg.pass');
    return x;
  }
}
class Downflow_super_method_arg extends Upflow_super_method_arg {
  @override
  int pass(int x) {
    p('fixture.dart:60:7 Downflow_super_method_arg.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg() {
  p('fixture.dart:66:6 flow_super_method_arg');
  final a = source();
  final u = 20;
  final o = Downflow_super_method_arg();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg_string {
  String pass(String x) {
    p('fixture.dart:76:10 Upflow_super_method_arg_string.pass');
    return x;
  }
}
class Downflow_super_method_arg_string extends Upflow_super_method_arg_string {
  @override
  String pass(String x) {
    p('fixture.dart:83:10 Downflow_super_method_arg_string.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg_string() {
  p('fixture.dart:89:6 flow_super_method_arg_string');
  final a = sourceString();
  final u = "c20";
  final o = Downflow_super_method_arg_string();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_1 {
  int pass(int x) {
    p('fixture.dart:99:7 Upctrl_1.pass');
    return x;
  }
}
class Downctrl_1 extends Upctrl_1 {
  @override
  int pass(int x) {
    p('fixture.dart:106:7 Downctrl_1.pass');
    return super.pass(x);
  }
}

void ctrl_1() {
  p('fixture.dart:112:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Downctrl_1();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_2 {
  String pass(String x) {
    p('fixture.dart:122:10 Upctrl_2.pass');
    return x;
  }
}
class Downctrl_2 extends Upctrl_2 {
  @override
  String pass(String x) {
    p('fixture.dart:129:10 Downctrl_2.pass');
    return super.pass(x);
  }
}

void ctrl_2() {
  p('fixture.dart:135:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final o = Downctrl_2();
  final r = o.pass(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg': flow_super_method_arg, 'flow_super_method_arg_string': flow_super_method_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
