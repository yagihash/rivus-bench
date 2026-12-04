import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The body does not run at the call, but when the iterable is iterated; each yield suspends it.
Iterable<int> gen(int n) sync* {
  final $a = p('fixture.dart:6:15 gen'); try {
  t(2);
  yield n;
  if (d()) {
    t(3);
    yield n + 1;
  }
  t(4);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:17:6 fixture'); try {
  t(1);
  var it = gen(1);
  t(5);
  for (var x in it) {
    t(6);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield(int v) sync* {
  final $a = p('fixture.dart:30:15 giveflow_sync_star_yield'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_sync_star_yield() {
  final $a = p('fixture.dart:35:6 flow_sync_star_yield'); try {
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Iterable<int> givectrl_1(int v) sync* {
  final $a = p('fixture.dart:46:15 givectrl_1'); try {
  yield v;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:51:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in givectrl_1(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield': flow_sync_star_yield, 'ctrl_1': ctrl_1};
