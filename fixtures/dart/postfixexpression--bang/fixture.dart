import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ! (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  // A null operand throws, and nothing catches it: the run ends with a throw.
  final a = d() ? 5 : null;
  final b = a!;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_null_assert() {
  p('fixture.dart:21:6 flow_null_assert');
  final u = 20;
  final int? n = source();
  final x = n!;
  sink(x);
}

void flow_null_assert_string() {
  p('fixture.dart:29:6 flow_null_assert_string');
  final u = "c20";
  final String? n = sourceString();
  final x = n!;
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:37:6 ctrl_1');
  final u = source();
  final int? n = 10;
  final x = n!;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:45:6 ctrl_2');
  final u = sourceString();
  final String? n = "c10";
  final x = n!;
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_assert': flow_null_assert, 'flow_null_assert_string': flow_null_assert_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
