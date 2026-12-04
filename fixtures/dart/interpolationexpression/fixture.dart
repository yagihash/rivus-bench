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
  // $name and ${expr}: the expression is evaluated when the string is built, a condition inside too.
  final a = Tag(2);
  final s = 'x ${d() ? m3() : m4()} y ${a.n} z $a';
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
