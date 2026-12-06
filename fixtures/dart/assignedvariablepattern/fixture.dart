import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The variables exist before the pattern; it assigns them and declares nothing.
  int a = 0;
  int b = 0;
  [a, b] = [d() ? 1 : 2, 5];
  if (a == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_assignvar_swap() {
  p('fixture.dart:20:6 flow_assignvar_swap');
  int a = 10;
  int b = source();
  final u = 30;
  [a, b] = [b, a];
  sink(a);
}

void ctrl_1() {
  p('fixture.dart:29:6 ctrl_1');
  int a = 10;
  int b = 20;
  final u = source();
  [a, b] = [b, a];
  sink(a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assignvar_swap': flow_assignvar_swap, 'ctrl_1': ctrl_1};
