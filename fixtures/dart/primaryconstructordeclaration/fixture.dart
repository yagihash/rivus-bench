import '../../../harness/rt/dart/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
class P(final int x, var int y) {
  int z = m2();

  this {
    final $a = p('fixture.dart:8:3 P'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int sum() {
    final $a = p('fixture.dart:13:7 P.sum'); try {
    t(3);
    return x + y + z;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:20:6 fixture'); try {
  t(1);
  var p = P(1, 2);
  if (d()) {
    p.y = 5;
  }
  var s = p.sum();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:31:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_primary_arg_field() {
  final $a = p('fixture.dart:39:6 flow_primary_arg_field'); try {
  final a = source();
  final u = 20;
  final r = P(a, 1).x;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:47:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = P(a, 1).x;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field': flow_primary_arg_field, 'ctrl_1': ctrl_1};
