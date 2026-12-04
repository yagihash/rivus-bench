import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Future<int> inc(int x) async {
  final $a = p('fixture.dart:5:13 inc'); try {
  t(2);
  return x + 1;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<int> maybe(int x) async {
  final $a = p('fixture.dart:11:13 maybe'); try {
  if (d()) {
    t(3);
    throw x;
  }
  return x;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:20:14 fixture'); try {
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
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
