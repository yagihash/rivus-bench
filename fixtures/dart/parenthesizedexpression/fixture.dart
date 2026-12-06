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

void ctrl_1() {
  p('fixture.dart:19:6 ctrl_1');
  final u = source();
  final x = (10);
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_paren': flow_paren, 'ctrl_1': ctrl_1};
