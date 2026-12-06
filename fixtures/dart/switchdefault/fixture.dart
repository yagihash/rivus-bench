import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      break;
    default:
      t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_default_case() {
  p('fixture.dart:19:6 flow_default_case');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = source();
      break;
    default:
      x = 20;
  }
  sink(x);
}

void flow_default_default() {
  p('fixture.dart:34:6 flow_default_default');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = source();
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:49:6 ctrl_1');
  var x = 0;
  final u = source();
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case': flow_default_case, 'flow_default_default': flow_default_default, 'ctrl_1': ctrl_1};
