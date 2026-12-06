import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var n = 0; n < 2 && d(); n++) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_for3_body() {
  p('fixture.dart:14:6 flow_for3_body');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = source();
  }
  sink(x);
}

void flow_for3_skip() {
  p('fixture.dart:25:6 flow_for3_skip');
  var x = source();
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void flow_for3_cond() {
  p('fixture.dart:36:6 flow_for3_cond');
  var x = 10;
  final c = source();
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:47:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for3_body': flow_for3_body, 'flow_for3_skip': flow_for3_skip, 'flow_for3_cond': flow_for3_cond, 'ctrl_1': ctrl_1};
