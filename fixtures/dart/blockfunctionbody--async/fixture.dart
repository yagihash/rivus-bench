import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body runs at the call up to its first await; the caller goes on, and awaits the result later.
Future<int> pick(int x) async {
  final $a = p('fixture.dart:6:13 pick'); try {
  t(2);
  if (d()) {
    t(3);
    return x;
  }
  await null;
  t(4);
  return -x;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:18:14 fixture'); try {
  t(1);
  var f = pick(1);
  t(5);
  var r = await f;
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return(int v) async {
  final $a = p('fixture.dart:29:13 giveflow_async_return'); try {
  return v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> flow_async_return() async {
  final $a = p('fixture.dart:34:14 flow_async_return'); try {
  final a = source();
  final u = 20;
  final r = await giveflow_async_return(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<int> givectrl_1(int v) async {
  final $a = p('fixture.dart:42:13 givectrl_1'); try {
  return v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> ctrl_1() async {
  final $a = p('fixture.dart:47:14 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = await givectrl_1(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_async_return': flow_async_return, 'ctrl_1': ctrl_1};
