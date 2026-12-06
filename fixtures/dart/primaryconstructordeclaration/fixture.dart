import 'package:rivus_bench_rt/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class P(final int x, var int y) {
  int z = m2();

  this {
    p('fixture.dart:8:3 P');
    t(4);
  }

  int sum() {
    p('fixture.dart:13:7 P.sum');
    t(3);
    return x + y + z;
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var p = P(1, 2);
  if (d()) {
    p.y = 5;
  }
  var s = p.sum();
  t(9);
}

int m2() {
  p('fixture.dart:31:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field(final int x, var int y) {
  this {
    p('fixture.dart:40:3 Pdflow_primary_arg_field');
  }
}

void flow_primary_arg_field() {
  p('fixture.dart:45:6 flow_primary_arg_field');
  final a = source();
  final u = 20;
  final r = Pdflow_primary_arg_field(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field_string(final String x, var String y) {
  this {
    p('fixture.dart:54:3 Pdflow_primary_arg_field_string');
  }
}

void flow_primary_arg_field_string() {
  p('fixture.dart:59:6 flow_primary_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Pdflow_primary_arg_field_string(a, "mark").x;
  sinkString(r);
}

class Pdctrl_1(final int x, var int y) {
  this {
    p('fixture.dart:68:3 Pdctrl_1');
  }
}

void ctrl_1() {
  p('fixture.dart:73:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Pdctrl_1(a, -5).x;
  sink(r);
}

class Pdctrl_2(final String x, var String y) {
  this {
    p('fixture.dart:82:3 Pdctrl_2');
  }
}

void ctrl_2() {
  p('fixture.dart:87:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Pdctrl_2(a, "mark").x;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field': flow_primary_arg_field, 'flow_primary_arg_field_string': flow_primary_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
