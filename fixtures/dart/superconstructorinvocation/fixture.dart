import 'package:rivus_bench_rt/rt.dart';

// super(...) is the last entry of the initializer list: the entries before it run first, then
// its arguments, then the super constructor, then the body. super(...) calls the unnamed
// constructor of the superclass, super.other(...) a named one.
class Base {
  final int a;
  Base(this.a) {
    p('fixture.dart:8:3 Base');
    t(4);
  }

  Base.other(this.a) {
    p('fixture.dart:13:8 Base.other');
    t(6);
  }
}

class Derived extends Base {
  final int b;

  Derived(int v)
      : b = m2(),
        super(
            m3() + v) {
    p('fixture.dart:22:3 Derived');
    t(5);
  }

  Derived.other(int v)
      : b = m4(),
        super.other(
            m5() + v) {
    p('fixture.dart:30:11 Derived.other');
    t(7);
  }
}

void fixture() {
  p('fixture.dart:39:6 fixture');
  t(1);
  var o = Derived(1);
  if (d()) {
    o = Derived.other(2);
  }
  t(9);
}

int m2() {
  p('fixture.dart:49:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:55:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:61:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:67:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field {
  final int a;

  Sbflow_super_call_arg_field(this.a) {
    p('fixture.dart:78:3 Sbflow_super_call_arg_field');
  }
}

class Sdflow_super_call_arg_field extends Sbflow_super_call_arg_field {
  Sdflow_super_call_arg_field(int v)
      : super(v);
}

void flow_super_call_arg_field() {
  p('fixture.dart:88:6 flow_super_call_arg_field');
  final a = source();
  final u = 20;
  final r = Sdflow_super_call_arg_field(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field_string {
  final String a;

  Sbflow_super_call_arg_field_string(this.a) {
    p('fixture.dart:99:3 Sbflow_super_call_arg_field_string');
  }
}

class Sdflow_super_call_arg_field_string extends Sbflow_super_call_arg_field_string {
  Sdflow_super_call_arg_field_string(String v)
      : super(v);
}

void flow_super_call_arg_field_string() {
  p('fixture.dart:109:6 flow_super_call_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string(a).a;
  sinkString(r);
}

class Sbctrl_1 {
  final int a;

  Sbctrl_1(this.a) {
    p('fixture.dart:120:3 Sbctrl_1');
  }
}

class Sdctrl_1 extends Sbctrl_1 {
  Sdctrl_1(int v)
      : super(v);
}

void ctrl_1() {
  p('fixture.dart:130:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Sdctrl_1(a).a;
  sink(r);
}

class Sbctrl_2 {
  final String a;

  Sbctrl_2(this.a) {
    p('fixture.dart:141:3 Sbctrl_2');
  }
}

class Sdctrl_2 extends Sbctrl_2 {
  Sdctrl_2(String v)
      : super(v);
}

void ctrl_2() {
  p('fixture.dart:151:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Sdctrl_2(a).a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field': flow_super_call_arg_field, 'flow_super_call_arg_field_string': flow_super_call_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
