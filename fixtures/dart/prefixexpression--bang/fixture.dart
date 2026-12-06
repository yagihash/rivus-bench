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
  final u = 30;
  final r = !(source() >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void flow_not_bool() {
  p('fixture.dart:28:6 flow_not_bool');
  final u = 30;
  final r = !(10 >= 0);
  final s = !source().isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctrl_1() {
  p('fixture.dart:36:6 ctrl_1');
  final u = source();
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

final Map<String, dynamic Function()> flowVariants = {'flow_not': flow_not, 'flow_not_bool': flow_not_bool, 'ctrl_1': ctrl_1};
