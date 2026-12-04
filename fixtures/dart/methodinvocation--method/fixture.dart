import '../../../harness/rt/dart/rt.dart';

class Counter {
  int n = 0;

  int bump(int by) {
    final $a = p('fixture.dart:6:7 Counter.bump'); try {
    n += by;
    t(2);
    return n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  void reset() {
    final $a = p('fixture.dart:13:8 Counter.reset'); try {
    n = 0;
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:20:6 fixture'); try {
  t(1);
  var c = Counter();
  c.bump(1);
  if (d()) {
    c.reset();
  }
  var r = c.bump(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
