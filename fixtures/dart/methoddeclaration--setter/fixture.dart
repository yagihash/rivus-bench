import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  set n(int v) {
    final $a = p('fixture.dart:6:7 Box.n'); try {
    t(2);
    _n = v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get n {
    final $a = p('fixture.dart:12:11 Box.n'); try {
    t(3);
    return _n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:19:6 fixture'); try {
  t(1);
  final b = Box();
  b.n = 4;
  if (d()) {
    b.n = 5;
  }
  final x = b.n;
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
