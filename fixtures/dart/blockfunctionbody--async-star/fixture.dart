import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body does not run at the call, but when the stream is listened to; each yield waits for the listener.
Stream<int> gen(int n) async* {
  p('fixture.dart:6:13 gen');
  t(2);
  yield n;
  if (d()) {
    t(3);
    yield n + 1;
  }
  t(4);
}

Future<void> fixture() async {
  p('fixture.dart:17:14 fixture');
  t(1);
  var s = gen(1);
  t(5);
  var l = await s.toList();
  t(10 + l.length);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield(int v) async* {
  p('fixture.dart:28:13 giveflow_async_star_yield');
  yield v;
}

Future<void> flow_async_star_yield() async {
  p('fixture.dart:33:14 flow_async_star_yield');
  final a = source();
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> giveflow_async_star_yield_string(String v) async* {
  p('fixture.dart:44:16 giveflow_async_star_yield_string');
  yield v;
}

Future<void> flow_async_star_yield_string() async {
  p('fixture.dart:49:14 flow_async_star_yield_string');
  final a = sourceString();
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<int> givectrl_1(int v) async* {
  p('fixture.dart:60:13 givectrl_1');
  yield v;
}

Future<void> ctrl_1() async {
  p('fixture.dart:65:14 ctrl_1');
  final a = 10;
  final u = source();
  var r = 0;
  await for (final x in givectrl_1(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> givectrl_2(String v) async* {
  p('fixture.dart:76:16 givectrl_2');
  yield v;
}

Future<void> ctrl_2() async {
  p('fixture.dart:81:14 ctrl_2');
  final a = "c10";
  final u = sourceString();
  var r = "";
  await for (final x in givectrl_2(a)) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield': flow_async_star_yield, 'flow_async_star_yield_string': flow_async_star_yield_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
