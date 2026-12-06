import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body does not run at the call, but when the iterable is iterated; each yield suspends it.
Iterable<int> gen(int n) sync* {
  p('fixture.dart:6:15 gen');
  t(2);
  yield n;
  if (d()) {
    t(3);
    yield n + 1;
  }
  t(4);
}

void fixture() {
  p('fixture.dart:17:6 fixture');
  t(1);
  var it = gen(1);
  t(5);
  for (var x in it) {
    t(6);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield(int v) sync* {
  p('fixture.dart:30:15 giveflow_sync_star_yield');
  yield v;
}

void flow_sync_star_yield() {
  p('fixture.dart:35:6 flow_sync_star_yield');
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield(a)) {
    r = x;
  }
  sink(r);
}

Iterable<String> giveflow_sync_star_yield_string(String v) sync* {
  p('fixture.dart:46:18 giveflow_sync_star_yield_string');
  yield v;
}

void flow_sync_star_yield_string() {
  p('fixture.dart:51:6 flow_sync_star_yield_string');
  final a = sourceString();
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<int> givectrl_1(int v) sync* {
  p('fixture.dart:62:15 givectrl_1');
  yield v;
}

void ctrl_1() {
  p('fixture.dart:67:6 ctrl_1');
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in givectrl_1(a)) {
    r = x;
  }
  sink(r);
}

Iterable<String> givectrl_2(String v) sync* {
  p('fixture.dart:78:18 givectrl_2');
  yield v;
}

void ctrl_2() {
  p('fixture.dart:83:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  var r = "";
  for (final x in givectrl_2(a)) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield': flow_sync_star_yield, 'flow_sync_star_yield_string': flow_sync_star_yield_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
