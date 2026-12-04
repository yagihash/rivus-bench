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
