import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body does not run at the call, but when the stream is listened to; each yield waits for the listener.
Stream<int> gen(int n) async* {
  final $a = p('fixture.dart:6:13 gen'); try {
  t(2);
  yield n;
  if (d()) {
    t(3);
    yield n + 1;
  }
  t(4);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:17:14 fixture'); try {
  t(1);
  var s = gen(1);
  t(5);
  var l = await s.toList();
  t(10 + l.length);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield(int v) async* {
  final $a = p('fixture.dart:28:13 giveflow_async_star_yield'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> flow_async_star_yield() async {
  final $a = p('fixture.dart:33:14 flow_async_star_yield'); try {
  final a = source();
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Stream<int> givectrl_1(int v) async* {
  final $a = p('fixture.dart:44:13 givectrl_1'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> ctrl_1() async {
  final $a = p('fixture.dart:49:14 ctrl_1'); try {
  final a = 10;
  final u = source();
  var r = 0;
  await for (final x in givectrl_1(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield': flow_async_star_yield, 'ctrl_1': ctrl_1};
