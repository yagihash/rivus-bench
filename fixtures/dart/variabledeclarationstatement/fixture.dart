import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var a = 1, b = 2;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_vardecl_declarator() {
  p('fixture.dart:12:6 flow_vardecl_declarator');
  final u = 20;
  var x = source(), y = x;
  sink(y);
}

void flow_vardecl_declarator_string() {
  p('fixture.dart:19:6 flow_vardecl_declarator_string');
  final u = "c20";
  var x = sourceString(), y = x;
  sinkString(y);
}

void ctrl_1() {
  p('fixture.dart:26:6 ctrl_1');
  final u = source();
  var x = 10, y = x;
  sink(y);
}

void ctrl_2() {
  p('fixture.dart:33:6 ctrl_2');
  final u = sourceString();
  var x = "c10", y = x;
  sinkString(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_vardecl_declarator': flow_vardecl_declarator, 'flow_vardecl_declarator_string': flow_vardecl_declarator_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
