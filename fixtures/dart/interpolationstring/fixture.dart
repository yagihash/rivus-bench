import '../../../harness/rt/dart/rt.dart';

class Tag {
  final int n;
  Tag(this.n);

  @override
  String toString() {
    final $a = p('fixture.dart:8:10 Tag.toString'); try {
    t(2);
    return 'tag$n';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

int m3() {
  final $a = p('fixture.dart:15:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m4() {
  final $a = p('fixture.dart:21:5 m4'); try {
  t(4);
  return 4;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:27:6 fixture'); try {
  t(1);
  // The text between the interpolations makes no call; the expressions run in written order.
  final s = 'one ${m3()} two ${m4()} three';
  final t2 = 'plain text';
  if (d()) {
    final u = 'again ${m4()}';
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
