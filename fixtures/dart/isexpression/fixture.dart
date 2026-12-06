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
  final u = 30;
  final Object o1 = source() >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

void flow_type_test_index() {
  p('fixture.dart:26:6 flow_type_test_index');
  final u = 30;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][source() & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:35:6 ctrl_1');
  final u = source();
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_type_test': flow_type_test, 'flow_type_test_index': flow_type_test_index, 'ctrl_1': ctrl_1};
