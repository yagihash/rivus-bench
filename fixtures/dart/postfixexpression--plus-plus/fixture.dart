import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ++ (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  var n = d() ? 6 : 3;
  final m = n++;
  t(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_value() {
  p('fixture.dart:20:6 flow_old_value');
  final u = 20;
  var n = source();
  final x = n++;
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:28:6 ctrl_1');
  final u = source();
  var n = 10;
  final x = n++;
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_value': flow_old_value, 'ctrl_1': ctrl_1};
