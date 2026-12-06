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

void flow_block_outer_string() {
  p('fixture.dart:24:6 flow_block_outer_string');
  var x = sourceString();
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:34:6 ctrl_1');
  var x = 10;
  {
    final x = source();
    final y = x;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:44:6 ctrl_2');
  var x = "c10";
  {
    final x = sourceString();
    final y = x;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer': flow_block_outer, 'flow_block_outer_string': flow_block_outer_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
