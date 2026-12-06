import 'package:rivus_bench_rt/rt.dart';

// A super formal parameter passes its argument to the super constructor. The initializer
// list has no super(...) entry, so the super constructor is called implicitly, after the list.
class Base {
  final int a;
  Base(this.a) {
    p('fixture.dart:7:3 Base');
    t(3);
  }
}

class Derived extends Base {
  final int b;

  Derived(super.a)
      : b = m2() {
    p('fixture.dart:16:3 Derived');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:23:6 fixture');
  t(1);
  var o = Derived(1);
  t(9);
}

int m2() {
  p('fixture.dart:30:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field {
  final int a;

  Spflow_superformal_arg_field(this.a) {
    p('fixture.dart:41:3 Spflow_superformal_arg_field');
  }
}

class Sqflow_superformal_arg_field extends Spflow_superformal_arg_field {
  Sqflow_superformal_arg_field(super.a);
}

void flow_superformal_arg_field() {
  p('fixture.dart:50:6 flow_superformal_arg_field');
  final a = source();
  final u = 20;
  final r = Sqflow_superformal_arg_field(a).a;
  sink(r);
}

class Spflow_superformal_arg_field_string {
  final String a;

  Spflow_superformal_arg_field_string(this.a) {
    p('fixture.dart:61:3 Spflow_superformal_arg_field_string');
  }
}

class Sqflow_superformal_arg_field_string extends Spflow_superformal_arg_field_string {
  Sqflow_superformal_arg_field_string(super.a);
}

void flow_superformal_arg_field_string() {
  p('fixture.dart:70:6 flow_superformal_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string(a).a;
  sinkString(r);
}

class Spctrl_1 {
  final int a;

  Spctrl_1(this.a) {
    p('fixture.dart:81:3 Spctrl_1');
  }
}

class Sqctrl_1 extends Spctrl_1 {
  Sqctrl_1(super.a);
}

void ctrl_1() {
  p('fixture.dart:90:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Sqctrl_1(a).a;
  sink(r);
}

class Spctrl_2 {
  final String a;

  Spctrl_2(this.a) {
    p('fixture.dart:101:3 Spctrl_2');
  }
}

class Sqctrl_2 extends Spctrl_2 {
  Sqctrl_2(super.a);
}

void ctrl_2() {
  p('fixture.dart:110:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Sqctrl_2(a).a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field': flow_superformal_arg_field, 'flow_superformal_arg_field_string': flow_superformal_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
