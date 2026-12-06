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

void ctrl_1() {
  p('fixture.dart:19:6 ctrl_1');
  final u = source();
  var x = 10, y = x;
  sink(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_vardecl_declarator': flow_vardecl_declarator, 'ctrl_1': ctrl_1};
