import 'package:rivus_bench_rt/rt.dart';

// A field formal parameter sets its field before the initializer list runs, so an entry
// of the list can read it. A default value is a constant, so nothing runs for it.
class Ff {
  final int a;
  final int b;

  Ff([this.a = 7])
      : b = a + m3() {
    p('fixture.dart:9:3 Ff');
    t(4);
  }

  Ff.dflt([this.a = 8])
      : b = m2() {
    p('fixture.dart:15:6 Ff.dflt');
    t(5);
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var o = Ff(1);
  if (d()) {
    o = Ff.dflt();
  }
  t(9);
}

int m2() {
  p('fixture.dart:32:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:38:5 m3');
  t(3);
  return 3;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ffflow_formal_arg_field {
  final int a;
  Ffflow_formal_arg_field(this.a);
}

void flow_formal_arg_field() {
  p('fixture.dart:51:6 flow_formal_arg_field');
  final a = source();
  final u = 20;
  final r = Ffflow_formal_arg_field(a).a;
  sink(r);
}

class Ffflow_formal_arg_field_string {
  final String a;
  Ffflow_formal_arg_field_string(this.a);
}

void flow_formal_arg_field_string() {
  p('fixture.dart:64:6 flow_formal_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Ffflow_formal_arg_field_string(a).a;
  sinkString(r);
}

class Ffctrl_1 {
  final int a;
  Ffctrl_1(this.a);
}

void ctrl_1() {
  p('fixture.dart:77:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Ffctrl_1(a).a;
  sink(r);
}

class Ffctrl_2 {
  final String a;
  Ffctrl_2(this.a);
}

void ctrl_2() {
  p('fixture.dart:90:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Ffctrl_2(a).a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_formal_arg_field': flow_formal_arg_field, 'flow_formal_arg_field_string': flow_formal_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
