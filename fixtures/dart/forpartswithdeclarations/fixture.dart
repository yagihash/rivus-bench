import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Two variables and two updates; the loop ends when they meet or d() is false.
  for (var i = 0, j = 4; i < j - 2 && d(); i++, j--) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forparts_first() {
  p('fixture.dart:15:6 flow_forparts_first');
  var x = 30;
  final u = 40;
  for (var i = source(), j = 20; d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_second() {
  p('fixture.dart:26:6 flow_forparts_second');
  var x = 30;
  final u = 40;
  for (var i = 10, j = source(); d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_skip() {
  p('fixture.dart:37:6 flow_forparts_skip');
  var x = source();
  final u = 40;
  for (var i = 10, j = 20; d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:48:6 ctrl_1');
  var x = 30;
  final u = source();
  for (var i = 10, j = 20; d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first': flow_forparts_first, 'flow_forparts_second': flow_forparts_second, 'flow_forparts_skip': flow_forparts_skip, 'ctrl_1': ctrl_1};
