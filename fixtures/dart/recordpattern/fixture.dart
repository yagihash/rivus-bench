import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // The shape of the record must match: the positional field and the named one.
  final Object r = d() ? (1, x: 2) : (1, 2);
  if (r case (var a, x: var b)) {
    t(2);
    if (b == a) {
      t(3);
    }
  } else {
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_recpat_named() {
  final $a = p('fixture.dart:21:6 flow_recpat_named'); try {
  final r = (10, x: source());
  final u = 30;
  var (_, x: b) = r;
  sink(b);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:29:6 ctrl_1'); try {
  final r = (10, x: 20);
  final u = source();
  var (_, x: b) = r;
  sink(b);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_recpat_named': flow_recpat_named, 'ctrl_1': ctrl_1};
