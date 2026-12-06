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
    return v;
  }
}

void fixture() {
  p('fixture.dart:40:6 fixture');
  t(1);
  // Virtual dispatch: the static type is Base, the object decides.
  Base b = Base();
  if (d()) {
    b = Sub();
  }
  b.m();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field {
  int s = 0;
  int take() {
    p('fixture.dart:56:7 Upflow_extends_inherited_field.take');
    return s;
  }
}
class Downflow_extends_inherited_field extends Upflow_extends_inherited_field {}

void flow_extends_inherited_field() {
  p('fixture.dart:63:6 flow_extends_inherited_field');
  final a = source();
  final u = 20;
  final o = Downflow_extends_inherited_field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field_string {
  String s = "";
  String take() {
    p('fixture.dart:75:10 Upflow_extends_inherited_field_string.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string extends Upflow_extends_inherited_field_string {}

void flow_extends_inherited_field_string() {
  p('fixture.dart:82:6 flow_extends_inherited_field_string');
  final a = sourceString();
  final u = "c20";
  final o = Downflow_extends_inherited_field_string();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upctrl_1 {
  int s = 0;
  int take() {
    p('fixture.dart:94:7 Upctrl_1.take');
    return s;
  }
}
class Downctrl_1 extends Upctrl_1 {}

void ctrl_1() {
  p('fixture.dart:101:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Downctrl_1();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_2 {
  String s = "";
  String take() {
    p('fixture.dart:113:10 Upctrl_2.take');
    return s;
  }
}
class Downctrl_2 extends Upctrl_2 {}

void ctrl_2() {
  p('fixture.dart:120:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final o = Downctrl_2();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field': flow_extends_inherited_field, 'flow_extends_inherited_field_string': flow_extends_inherited_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
