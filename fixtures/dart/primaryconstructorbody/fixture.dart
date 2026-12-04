import '../../../harness/rt/dart/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class Q(final int x) {
  final int y;

  this : y = x + m2() {
    final $a = p('fixture.dart:8:3 Q'); try {
    if (d()) {
      t(3);
    } else {
      t(4);
    }
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:18:6 fixture'); try {
  t(1);
  var q = Q(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:25:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_body_init_field() {
  final $a = p('fixture.dart:33:6 flow_body_init_field'); try {
  final a = source();
  final u = 20;
  final r = Q(a).y;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:41:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Q(a).y;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field': flow_body_init_field, 'ctrl_1': ctrl_1};
