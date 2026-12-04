import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A map pattern needs the key, and does not care about the other entries.
  final m = d() ? {'a': 1, 'b': 2} : {'b': 2};
  if (m case {'a': var v}) {
    if (v == 1) {
      t(2);
    }
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_mappat_key() {
  final $a = p('fixture.dart:20:6 flow_mappat_key'); try {
  final m = {1: 10, 2: source()};
  final u = 30;
  if (m case {2: var v}) {
    sink(v);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:29:6 ctrl_1'); try {
  final m = {1: 10, 2: 20};
  final u = source();
  if (m case {2: var v}) {
    sink(v);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_mappat_key': flow_mappat_key, 'ctrl_1': ctrl_1};
