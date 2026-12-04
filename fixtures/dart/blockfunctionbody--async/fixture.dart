import '../../../harness/rt/dart/rt.dart';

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

Future<int> givectrl_1(int v) async {
  p('fixture.dart:42:13 givectrl_1');
  return v;
}

Future<void> ctrl_1() async {
  p('fixture.dart:47:14 ctrl_1');
  final a = 10;
  final u = source();
  final r = await givectrl_1(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return': flow_async_return, 'ctrl_1': ctrl_1};
