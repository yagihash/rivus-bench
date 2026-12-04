import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Future<void> fixture() async {
  final $a = p('fixture.dart:5:14 fixture'); try {
  t(1);
  var s = Stream<int>.fromIterable([1, 2]);
  await for (var x in s) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
