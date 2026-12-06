import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Future<int> inc(int x) async {
  p('fixture.dart:5:13 inc');
  t(2);
  return x + 1;
}

Future<int> maybe(int x) async {
  p('fixture.dart:11:13 maybe');
  if (d()) {
    t(3);
    throw x;
  }
  return x;
}

Future<void> fixture() async {
  p('fixture.dart:20:14 fixture');
  t(1);
  var a = await inc(1);
  if (d()) {
    a = await inc(a);
  }
  // An await of a value that is not a future still suspends; a failed future throws at the await.
  var b = await a;
  try {
    b = await maybe(b);
    t(4);
  } catch (e) {
    t(5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> flow_await_future_value() async {
  p('fixture.dart:40:14 flow_await_future_value');
  final a = source();
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value_string() async {
  p('fixture.dart:48:14 flow_await_future_value_string');
  final a = sourceString();
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_1() async {
  p('fixture.dart:56:14 ctrl_1');
  final a = 10;
  final u = source();
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_2() async {
  p('fixture.dart:64:14 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = await Future<String>.value(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value': flow_await_future_value, 'flow_await_future_value_string': flow_await_future_value_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
