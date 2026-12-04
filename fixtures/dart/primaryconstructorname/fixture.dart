import '../../../harness/rt/dart/rt.dart';

// A primary constructor is written in the class header: its parameters declare the fields,
// and its initializers and body come in a `this` member of the class body.
// The name after the class name is the name of the primary constructor.
class R.make(final int x) {
  final int y;

  this : y = x + m2() {
    final $a = p('fixture.dart:9:3 R.make'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:15:6 fixture'); try {
  t(1);
  var r = R.make(1);
  if (d()) {
    r = R.make(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:25:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_named_primary_field() {
  final $a = p('fixture.dart:33:6 flow_named_primary_field'); try {
  final a = source();
  final u = 20;
  final r = R.make(a).x;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:41:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = R.make(a).x;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field': flow_named_primary_field, 'ctrl_1': ctrl_1};
