import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_block_outer() {
  p('fixture.dart:14:6 flow_block_outer');
  var x = source();
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:24:6 ctrl_1');
  var x = 10;
  {
    final x = source();
    final y = x;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer': flow_block_outer, 'ctrl_1': ctrl_1};
