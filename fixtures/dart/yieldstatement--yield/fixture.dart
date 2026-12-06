import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Iterable<int> gen(int n) sync* {
  p('fixture.dart:5:15 gen');
  yield n;
  t(2);
  if (d()) {
    yield n + 1;
    t(3);
  }
}

Stream<int> agen(int n) async* {
  p('fixture.dart:15:13 agen');
  yield n;
  t(4);
  if (d()) {
    yield n + 1;
    t(5);
  }
}

Future<void> fixture() async {
  p('fixture.dart:25:14 fixture');
  t(1);
  for (var x in gen(1)) {
    t(6);
  }
  await for (var y in agen(1)) {
    t(7);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_yield_value() {
  p('fixture.dart:39:6 flow_yield_value');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:41:17 gen');
    yield v;
  }
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

void flow_yield_value_string() {
  p('fixture.dart:54:6 flow_yield_value_string');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:56:20 gen');
    yield v;
  }
  final a = sourceString();
  final u = "c20";
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:69:6 ctrl_1');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:71:17 gen');
    yield v;
  }
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:84:6 ctrl_2');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:86:20 gen');
    yield v;
  }
  final a = "c10";
  final u = sourceString();
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value': flow_yield_value, 'flow_yield_value_string': flow_yield_value_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
