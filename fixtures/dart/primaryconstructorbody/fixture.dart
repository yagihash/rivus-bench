import 'package:rivus_bench_rt/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class Q(final int x) {
  final int y;

  this : y = x + m2() {
    p('fixture.dart:8:3 Q');
    if (d()) {
      t(3);
    } else {
      t(4);
    }
  }
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  var q = Q(1);
  t(9);
}

int m2() {
  p('fixture.dart:25:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Qbflow_body_init_field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:36:3 Qbflow_body_init_field');
  }
}

void flow_body_init_field() {
  p('fixture.dart:41:6 flow_body_init_field');
  final a = source();
  final u = 20;
  final r = Qbflow_body_init_field(a).y;
  sink(r);
}

class Qbflow_body_init_field_string(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:52:3 Qbflow_body_init_field_string');
  }
}

void flow_body_init_field_string() {
  p('fixture.dart:57:6 flow_body_init_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Qbflow_body_init_field_string(a).y;
  sinkString(r);
}

class Qbctrl_1(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:68:3 Qbctrl_1');
  }
}

void ctrl_1() {
  p('fixture.dart:73:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Qbctrl_1(a).y;
  sink(r);
}

class Qbctrl_2(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:84:3 Qbctrl_2');
  }
}

void ctrl_2() {
  p('fixture.dart:89:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Qbctrl_2(a).y;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field': flow_body_init_field, 'flow_body_init_field_string': flow_body_init_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
