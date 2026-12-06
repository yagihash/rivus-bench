import 'package:rivus_bench_rt/rt.dart';

// The operator rows on int, bool and nullable values. The operator is  (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final l = [1, 2];
  final i = d() ? 1 : 0;
  l[i] = 5;
  t(2);
  l[i] += 1;
  t(3);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_index_store() {
  p('fixture.dart:23:6 flow_index_store');
  final u = 30;
  final a = source();
  final k = 20;
  final l = [0, 1];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void flow_index_select() {
  p('fixture.dart:34:6 flow_index_select');
  final u = 30;
  final a = 10;
  final k = source();
  final l = [0, 1];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:45:6 ctrl_1');
  final u = source();
  final a = 10;
  final k = 20;
  final l = [0, 1];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_index_store': flow_index_store, 'flow_index_select': flow_index_select, 'ctrl_1': ctrl_1};
