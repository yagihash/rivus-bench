import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    throw 1;
  } catch (e) {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_thrown_param() {
  p('fixture.dart:17:6 flow_thrown_param');
  final u = 30;
  var x = 20;
  try {
    throw source();
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:29:6 ctrl_1');
  final u = 30;
  var x = source();
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param': flow_thrown_param, 'ctrl_1': ctrl_1};
