import '../../../harness/rt/dart/rt.dart';

// Type parameters are reified in Dart: the type argument decides a type test at run time.

class Box<T> {
  final T v;

  Box(this.v) {
    final $a = p('fixture.dart:8:3 Box'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  bool holds(Object o) {
    final $a = p('fixture.dart:13:8 Box.holds'); try {
    return o is T;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:19:6 fixture'); try {
  t(1);
  final Object o = d() ? 1 : 'a';
  final b = Box<int>(1);
  if (b.holds(o)) {
    t(3);
  } else {
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
