import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The length decides: [x, y] needs exactly two elements, the rest element takes any number.
  final l = d() ? [1, 2] : [1, 2, 3];
  if (l case [var x, var y]) {
    t(2);
  } else if (l case [var x, ...var rest]) {
    if (rest.length > 1) {
      t(3);
    }
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_listpat_second() {
  p('fixture.dart:20:6 flow_listpat_second');
  final l = [10, source()];
  final u = 30;
  if (l case [_, var x]) {
    sink(x);
  }
}

void ctrl_1() {
  p('fixture.dart:29:6 ctrl_1');
  final l = [10, 20];
  final u = source();
  if (l case [_, var x]) {
    sink(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_listpat_second': flow_listpat_second, 'ctrl_1': ctrl_1};
