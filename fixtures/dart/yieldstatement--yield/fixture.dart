import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Iterable<int> gen(int n) sync* {
  final $a = p('fixture.dart:5:15 gen'); try {
  yield n;
  t(2);
  if (d()) {
    yield n + 1;
    t(3);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Stream<int> agen(int n) async* {
  final $a = p('fixture.dart:15:13 agen'); try {
  yield n;
  t(4);
  if (d()) {
    yield n + 1;
    t(5);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:25:14 fixture'); try {
  t(1);
  for (var x in gen(1)) {
    t(6);
  }
  await for (var y in agen(1)) {
    t(7);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_yield_value() {
  final $a = p('fixture.dart:39:6 flow_yield_value'); try {
  Iterable<int> gen(int v) sync* {
    final $a = p('fixture.dart:41:17 gen'); try {
    yield v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:54:6 ctrl_1'); try {
  Iterable<int> gen(int v) sync* {
    final $a = p('fixture.dart:56:17 gen'); try {
    yield v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value': flow_yield_value, 'ctrl_1': ctrl_1};
