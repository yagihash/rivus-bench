import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int n;
  for (n = 0; n < 2 && d(); n++) {
    t(2);
  }
  t(3 + n);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forexpr_init() {
  p('fixture.dart:16:6 flow_forexpr_init');
  int n;
  var x = 20;
  final u = 30;
  for (n = source(); d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void flow_forexpr_skip() {
  p('fixture.dart:28:6 flow_forexpr_skip');
  int n;
  var x = source();
  final u = 30;
  for (n = 10; d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:40:6 ctrl_1');
  int n;
  var x = 20;
  final u = source();
  for (n = 10; d(); ) {
    x = n;
    break;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forexpr_init': flow_forexpr_init, 'flow_forexpr_skip': flow_forexpr_skip, 'ctrl_1': ctrl_1};
