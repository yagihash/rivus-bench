import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body runs at the call up to its first await; the caller goes on, and awaits the result later.
Future<int> pick(int x) async {
  p('fixture.dart:6:13 pick');
  t(2);
  if (d()) {
    t(3);
    return x;
  }
  await null;
  t(4);
  return -x;
}

Future<void> fixture() async {
  p('fixture.dart:18:14 fixture');
  t(1);
  var f = pick(1);
  t(5);
  var r = await f;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return(int v) async {
  p('fixture.dart:29:13 giveflow_async_return');
  return v;
}

Future<void> flow_async_return() async {
  p('fixture.dart:34:14 flow_async_return');
  final a = source();
  final u = 20;
  final r = await giveflow_async_return(a);
  sink(r);
}

Future<String> giveflow_async_return_string(String v) async {
  p('fixture.dart:42:16 giveflow_async_return_string');
  return v;
}

Future<void> flow_async_return_string() async {
  p('fixture.dart:47:14 flow_async_return_string');
  final a = sourceString();
  final u = "c20";
  final r = await giveflow_async_return_string(a);
  sinkString(r);
}

Future<int> givectrl_1(int v) async {
  p('fixture.dart:55:13 givectrl_1');
  return v;
}

Future<void> ctrl_1() async {
  p('fixture.dart:60:14 ctrl_1');
  final a = 10;
  final u = source();
  final r = await givectrl_1(a);
  sink(r);
}

Future<String> givectrl_2(String v) async {
  p('fixture.dart:68:16 givectrl_2');
  return v;
}

Future<void> ctrl_2() async {
  p('fixture.dart:73:14 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = await givectrl_2(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return': flow_async_return, 'flow_async_return_string': flow_async_return_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
