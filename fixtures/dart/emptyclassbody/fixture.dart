import '../../../harness/rt/dart/rt.dart';

// A class without a body: it has no members, only the default constructor.
class E;

class H {
  int m() {
    final $a = p('fixture.dart:7:7 H.m'); try {
    t(2);
    return 1;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:14:6 fixture'); try {
  t(1);
  final e = E();
  if (d()) {
    t(4);
  }
  final h = H();
  if (d()) {
    h.m();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
