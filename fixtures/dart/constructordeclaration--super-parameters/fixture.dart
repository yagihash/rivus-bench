import 'package:rivus_bench_rt/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Base {
  final int a;
  final int b;
  Base(this.a, this.b) {
    p('fixture.dart:9:3 Base');
    t(3);
  }
}

class Derived extends Base {
  Derived(super.a, super.b) {
    p('fixture.dart:16:3 Derived');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  final a = m2();
  var o = Derived(a, 1);
  t(9);
}

int m2() {
  p('fixture.dart:30:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field {
  final int a;
  final int b;
  Baseflow_super_arg_field(this.a, this.b);
}

class Derivedflow_super_arg_field extends Baseflow_super_arg_field {
  Derivedflow_super_arg_field(super.a, super.b);
}

void flow_super_arg_field() {
  p('fixture.dart:48:6 flow_super_arg_field');
  final a = source();
  final u = 20;
  final r = Derivedflow_super_arg_field(a, 0).a;
  sink(r);
}

class Baseflow_super_arg_field_string {
  final String a;
  final String b;
  Baseflow_super_arg_field_string(this.a, this.b);
}

class Derivedflow_super_arg_field_string extends Baseflow_super_arg_field_string {
  Derivedflow_super_arg_field_string(super.a, super.b);
}

void flow_super_arg_field_string() {
  p('fixture.dart:66:6 flow_super_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Derivedflow_super_arg_field_string(a, "").a;
  sinkString(r);
}

class Basectrl_1 {
  final int a;
  final int b;
  Basectrl_1(this.a, this.b);
}

class Derivedctrl_1 extends Basectrl_1 {
  Derivedctrl_1(super.a, super.b);
}

void ctrl_1() {
  p('fixture.dart:84:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Derivedctrl_1(a, 0).a;
  sink(r);
}

class Basectrl_2 {
  final String a;
  final String b;
  Basectrl_2(this.a, this.b);
}

class Derivedctrl_2 extends Basectrl_2 {
  Derivedctrl_2(super.a, super.b);
}

void ctrl_2() {
  p('fixture.dart:102:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Derivedctrl_2(a, "").a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field': flow_super_arg_field, 'flow_super_arg_field_string': flow_super_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
