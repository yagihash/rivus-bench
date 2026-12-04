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
