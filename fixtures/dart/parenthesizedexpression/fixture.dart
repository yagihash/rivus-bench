import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final x = (d() ? 1 : 2) * 3;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_paren() {
  p('fixture.dart:12:6 flow_paren');
  final u = 20;
  final x = (source());
  sink(x);
}

void flow_paren_string() {
  p('fixture.dart:19:6 flow_paren_string');
  final u = "c20";
  final x = (sourceString());
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:26:6 ctrl_1');
  final u = source();
  final x = (10);
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:33:6 ctrl_2');
  final u = sourceString();
  final x = ("c10");
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_paren': flow_paren, 'flow_paren_string': flow_paren_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
