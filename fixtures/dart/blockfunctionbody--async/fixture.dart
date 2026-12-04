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
