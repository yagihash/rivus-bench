import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final x = 'a' 'b';
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_joined() {
  p('fixture.dart:12:6 flow_joined');
  final a = source();
  final u = 20;
  final s = 'v' '${a}';
  final p = s.substring(1);
  final r = int.parse(p);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:22:6 ctrl_1');
  final a = 10;
  final u = source();
  final s = 'v' '${a}';
  final p = s.substring(1);
  final r = int.parse(p);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined': flow_joined, 'ctrl_1': ctrl_1};
