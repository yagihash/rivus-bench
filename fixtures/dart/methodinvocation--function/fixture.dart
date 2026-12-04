import '../../../harness/rt/dart/rt.dart';

// A call by name, with and without type arguments.
T first<T>(T a, T b) {
  final $a = p('fixture.dart:4:3 first'); try {
  t(2);
  return a;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:10:6 fixture'); try {
  t(1);
  var a = first<int>(1, 2);
  if (d()) {
    var b = first('a', 'b');
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
