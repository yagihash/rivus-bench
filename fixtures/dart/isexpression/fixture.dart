import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final Object o = d() ? 1 : 'a';
  if (o is int) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_type_test() {
  p('fixture.dart:17:6 flow_type_test');
  final u = 20;
  final Object o = source() >= 0 ? 7 : 'n';
  final r = o is int;
  sink(r ? 1 : 0);
}

void ctrl_1() {
  p('fixture.dart:25:6 ctrl_1');
  final u = source();
  final Object o = 10 >= 0 ? 7 : 'n';
  final r = o is int;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_type_test': flow_type_test, 'ctrl_1': ctrl_1};
