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
