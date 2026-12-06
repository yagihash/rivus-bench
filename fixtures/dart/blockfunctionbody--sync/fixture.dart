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

String giveflow_sync_return_string(String v) {
  p('fixture.dart:36:8 giveflow_sync_return_string');
  return v;
}

void flow_sync_return_string() {
  p('fixture.dart:41:6 flow_sync_return_string');
  final a = sourceString();
  final u = "c20";
  final r = giveflow_sync_return_string(a);
  sinkString(r);
}

int givectrl_1(int v) {
  p('fixture.dart:49:5 givectrl_1');
  return v;
}

void ctrl_1() {
  p('fixture.dart:54:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = givectrl_1(a);
  sink(r);
}

String givectrl_2(String v) {
  p('fixture.dart:62:8 givectrl_2');
  return v;
}

void ctrl_2() {
  p('fixture.dart:67:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = givectrl_2(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_return': flow_sync_return, 'flow_sync_return_string': flow_sync_return_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
