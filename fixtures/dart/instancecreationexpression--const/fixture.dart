import 'package:rivus_bench_rt/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
class Box {
  final int n;
  Box(this.n) {
    p('fixture.dart:7:3 Box');
    t(2);
  }

  Box.named(this.n) {
    p('fixture.dart:12:7 Box.named');
    t(3);
  }
}

class Cst {
  final int n;
  const Cst(this.n);

  int get twice {
    p('fixture.dart:22:11 Cst.twice');
    t(4);
    return n * 2;
  }
}

void fixture() {
  p('fixture.dart:29:6 fixture');
  t(1);
  // A constant object is made at compile time: no constructor runs for it.
  final k = d()
      ? const Cst(1)
      : const Cst(2);
  var s = k.twice;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Csflow_const_arg {
  final int n;
  const Csflow_const_arg(this.n);
}

void flow_const_arg() {
  p('fixture.dart:47:6 flow_const_arg');
  final a = source();
  final u = 20;
  final r = const Csflow_const_arg(-5).n + a;
  sink(r);
}

class Csflow_const_arg_string {
  final String n;
  const Csflow_const_arg_string(this.n);
}

void flow_const_arg_string() {
  p('fixture.dart:60:6 flow_const_arg_string');
  final a = sourceString();
  final u = "c20";
  final r = const Csflow_const_arg_string("mark").n + a;
  sinkString(r);
}

class Csctrl_1 {
  final int n;
  const Csctrl_1(this.n);
}

void ctrl_1() {
  p('fixture.dart:73:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = const Csctrl_1(-5).n + a;
  sink(r);
}

class Csctrl_2 {
  final String n;
  const Csctrl_2(this.n);
}

void ctrl_2() {
  p('fixture.dart:86:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = const Csctrl_2("mark").n + a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg': flow_const_arg, 'flow_const_arg_string': flow_const_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
