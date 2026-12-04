import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is  (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
  int? _n;

  int? get n {
    final $a = p('fixture.dart:9:12 Box.n'); try {
    t(5);
    return _n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  set n(int? x) {
    final $a = p('fixture.dart:15:7 Box.n'); try {
    t(6);
    _n = x;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  // o.n ??= x: the getter always runs; the setter (and the right operand) only when it gave null.
  final o = Box();
  if (d()) {
    o.n = 5;
  }
  o.n ??= (d() ? 6 : 7);
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
