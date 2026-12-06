import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ! (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  if (!d()) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_not() {
  p('fixture.dart:20:6 flow_not');
  final u = 20;
  final r = !(source() >= 0);
  sink(r ? 1 : 0);
}

void ctrl_1() {
  p('fixture.dart:27:6 ctrl_1');
  final u = source();
  final r = !(10 >= 0);
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_not': flow_not, 'ctrl_1': ctrl_1};
