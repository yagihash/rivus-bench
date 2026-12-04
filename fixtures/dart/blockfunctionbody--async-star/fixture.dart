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
