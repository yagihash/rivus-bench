import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // throw is an expression: it can stand in an operand and never produces a value.
  try {
    final a = d() ? 5 : null;
    final b = a ?? (throw 2);
    t(b);
  } catch (e) {
    t(8);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_thrown_param() {
  p('fixture.dart:19:6 flow_thrown_param');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw source());
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_left_operand() {
  p('fixture.dart:32:6 flow_left_operand');
  final u = 30;
  final int? n = d() ? source() : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:45:6 ctrl_1');
  final u = source();
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param': flow_thrown_param, 'flow_left_operand': flow_left_operand, 'ctrl_1': ctrl_1};
