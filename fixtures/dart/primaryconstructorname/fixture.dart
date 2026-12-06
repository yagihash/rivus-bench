import 'package:rivus_bench_rt/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
// The name after the class name is the name of the primary constructor.
class R.make(final int x) {
  final int y;

  this : y = x + m2() {
    p('fixture.dart:9:3 R.make');
    t(3);
  }
}

void fixture() {
  p('fixture.dart:15:6 fixture');
  t(1);
  var r = R.make(1);
  if (d()) {
    r = R.make(2);
  }
  t(9);
}

int m2() {
  p('fixture.dart:25:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:36:3 Rnflow_named_primary_field.make');
  }
}

void flow_named_primary_field() {
  p('fixture.dart:41:6 flow_named_primary_field');
  final a = source();
  final u = 20;
  final r = Rnflow_named_primary_field.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field_string.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:52:3 Rnflow_named_primary_field_string.make');
  }
}

void flow_named_primary_field_string() {
  p('fixture.dart:57:6 flow_named_primary_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Rnflow_named_primary_field_string.make(a).x;
  sinkString(r);
}

class Rnctrl_1.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:68:3 Rnctrl_1.make');
  }
}

void ctrl_1() {
  p('fixture.dart:73:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Rnctrl_1.make(a).x;
  sink(r);
}

class Rnctrl_2.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:84:3 Rnctrl_2.make');
  }
}

void ctrl_2() {
  p('fixture.dart:89:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Rnctrl_2.make(a).x;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field': flow_named_primary_field, 'flow_named_primary_field_string': flow_named_primary_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
