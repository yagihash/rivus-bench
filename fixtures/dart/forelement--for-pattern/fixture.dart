import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  final $a = p('fixture.dart:5:6 fixture'); try {
  t(1);
  final l = [for (var (i, j) = (0, 3); i < j && d(); i++, j--)
        m2() + i,
    m3(),
  ];
  t(10 + l.length);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:16:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:22:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
