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
  var a = Box(1);
  if (d()) {
    a = Box.named(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_implicit_arg_field {
  final int n;
  Bxflow_implicit_arg_field(this.n);
}

void flow_implicit_arg_field() {
  p('fixture.dart:46:6 flow_implicit_arg_field');
  final a = source();
  final u = 20;
  final r = Bxflow_implicit_arg_field(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field_string {
  final String n;
  Bxflow_implicit_arg_field_string(this.n);
}

void flow_implicit_arg_field_string() {
  p('fixture.dart:59:6 flow_implicit_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string(a).n;
  sinkString(r);
}

class Bxctrl_1 {
  final int n;
  Bxctrl_1(this.n);
}

void ctrl_1() {
  p('fixture.dart:72:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Bxctrl_1(a).n;
  sink(r);
}

class Bxctrl_2 {
  final String n;
  Bxctrl_2(this.n);
}

void ctrl_2() {
  p('fixture.dart:85:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Bxctrl_2(a).n;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field': flow_implicit_arg_field, 'flow_implicit_arg_field_string': flow_implicit_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
