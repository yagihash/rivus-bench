import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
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
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_mappat_key() {
  p('fixture.dart:20:6 flow_mappat_key');
  final m = {1: 10, 2: source()};
  final u = 30;
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctrl_1() {
  p('fixture.dart:29:6 ctrl_1');
  final m = {1: 10, 2: 20};
  final u = source();
  if (m case {2: var v}) {
    sink(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mappat_key': flow_mappat_key, 'ctrl_1': ctrl_1};
