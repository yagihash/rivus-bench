import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is = (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  var x = d() ? 6 : 3;
  x = 2;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_eq_right() {
  p('fixture.dart:20:6 flow_eq_right');
  final u = 30;
  final a = 10;
  final b = source();
  var x = a;
  x = b;
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:30:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_eq_right': flow_eq_right, 'ctrl_1': ctrl_1};
