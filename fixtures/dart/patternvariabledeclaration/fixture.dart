import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var (a, b) = (d() ? 1 : 2, 5);
  if (a == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_patdecl_second() {
  p('fixture.dart:17:6 flow_patdecl_second');
  final a = 10;
  final b = source();
  var (c, e) = (a, b);
  final u = 30;
  sink(e);
}

void ctrl_1() {
  p('fixture.dart:26:6 ctrl_1');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = source();
  sink(e);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patdecl_second': flow_patdecl_second, 'ctrl_1': ctrl_1};
