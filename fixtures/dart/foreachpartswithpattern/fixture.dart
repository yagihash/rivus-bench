import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var (a, b) in [(1, 2), (3, 4)]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_foreachpat_second() {
  p('fixture.dart:17:6 flow_foreachpat_second');
  final l = [(10, source())];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctrl_1() {
  p('fixture.dart:26:6 ctrl_1');
  final l = [(10, 20)];
  final u = source();
  for (var (a, b) in l) {
    sink(b);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachpat_second': flow_foreachpat_second, 'ctrl_1': ctrl_1};
