import 'package:rivus_bench_rt/rt.dart';

// A block body without a modifier runs synchronously: it returns early or falls through.
int pick(int x) {
  p('fixture.dart:4:5 pick');
  if (d()) {
    t(2);
    return x;
  }
  t(3);
  return -x;
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  var r = pick(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_sync_return(int v) {
  p('fixture.dart:23:5 giveflow_sync_return');
  return v;
}

void flow_sync_return() {
  p('fixture.dart:28:6 flow_sync_return');
  final a = source();
  final u = 20;
  final r = giveflow_sync_return(a);
  sink(r);
}

int givectrl_1(int v) {
  p('fixture.dart:36:5 givectrl_1');
  return v;
}

void ctrl_1() {
  p('fixture.dart:41:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = givectrl_1(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_return': flow_sync_return, 'ctrl_1': ctrl_1};
