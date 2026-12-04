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
  // toString() of the interpolated object runs when the string is built, in order.
  final a = Tag(1);
  final s = 'a $a b ${m3()} c';
  if (d()) {
    final u = '$a$a';
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_to_string() {
  final $a = p('fixture.dart:41:6 flow_to_string'); try {
  final a = source();
  final u = 20;
  final o = Tag(a);
  final s = 'v${o}';
  final p = s.substring(4);
  final r = int.parse(p);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:52:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final o = Tag(a);
  final s = 'v${o}';
  final p = s.substring(4);
  final r = int.parse(p);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_to_string': flow_to_string, 'ctrl_1': ctrl_1};
