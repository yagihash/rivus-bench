import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// yield* hands over to another generator: its values are the outer ones, its body runs inside the outer iteration.
Iterable<int> inner(int n) sync* {
  final $a = p('fixture.dart:6:15 inner'); try {
  t(3);
  yield n;
  if (d()) {
    t(4);
    yield n + 1;
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Iterable<int> outer(int n) sync* {
  final $a = p('fixture.dart:16:15 outer'); try {
  t(2);
  yield* inner(n);
  t(5);
  yield* [n, n];
  t(6);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Stream<int> ainner(int n) async* {
  final $a = p('fixture.dart:25:13 ainner'); try {
  t(7);
  yield n;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Stream<int> aouter(int n) async* {
  final $a = p('fixture.dart:31:13 aouter'); try {
  yield* ainner(n);
  t(8);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:37:14 fixture'); try {
  t(1);
  var o = outer(1);
  var l = o.toList();
  var a = aouter(1);
  var m = await a.toList();
  t(10 + l.length + m.length);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_yield_star_value() {
  final $a = p('fixture.dart:49:6 flow_yield_star_value'); try {
  Iterable<int> inner(int v) sync* {
    final $a = p('fixture.dart:51:17 inner'); try {
    yield v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  Iterable<int> outer(int v) sync* {
    final $a = p('fixture.dart:55:17 outer'); try {
    yield* inner(v);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:68:6 ctrl_1'); try {
  Iterable<int> inner(int v) sync* {
    final $a = p('fixture.dart:70:17 inner'); try {
    yield v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  Iterable<int> outer(int v) sync* {
    final $a = p('fixture.dart:74:17 outer'); try {
    yield* inner(v);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value': flow_yield_star_value, 'ctrl_1': ctrl_1};
