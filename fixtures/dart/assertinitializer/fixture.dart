import '../../../harness/rt/dart/rt.dart';

// With asserts off an assert of the initializer list is skipped: its condition is not
// evaluated, so m4() is never called, between the entries before and after it.
class As {
  final int a;
  final int b;

  As(int v)
      : a = m2(),
        assert(m4() > v, 'message'),
        b = m3() {
    final $a = p('fixture.dart:9:3 As'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:18:6 fixture'); try {
  t(1);
  var o = As(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:25:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:31:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m4() {
  final $a = p('fixture.dart:37:5 m4'); try {
  t(4);
  return 4;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
