import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

int m2() {
  final $a = p('fixture.dart:5:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:11:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> fixture() async {
  final $a = p('fixture.dart:17:14 fixture'); try {
  t(1);
  var s = Stream<int>.fromIterable([1, 2]);
  final l = [await for (var x in s)
        if (d())
          m2() + x,
    m3(),
  ];
  t(10 + l.length);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
