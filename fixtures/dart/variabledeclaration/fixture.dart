import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var a = 1, b = 2;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_declarator_initializer() {
  p('fixture.dart:12:6 flow_declarator_initializer');
  var x = source(), y = 20;
  sink(x);
}

void flow_declarator_initializer_string() {
  p('fixture.dart:18:6 flow_declarator_initializer_string');
  var x = sourceString(), y = "c20";
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:24:6 ctrl_1');
  var x = 10, y = source();
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:30:6 ctrl_2');
  var x = "c10", y = sourceString();
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer': flow_declarator_initializer, 'flow_declarator_initializer_string': flow_declarator_initializer_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
