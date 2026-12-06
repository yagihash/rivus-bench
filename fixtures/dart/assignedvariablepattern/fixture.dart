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

void flow_assignvar_swap_string() {
  p('fixture.dart:29:6 flow_assignvar_swap_string');
  String a = "c10";
  String b = sourceString();
  final u = "c30";
  [a, b] = [b, a];
  sinkString(a);
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  int a = 10;
  int b = 20;
  final u = source();
  [a, b] = [b, a];
  sink(a);
}

void ctrl_2() {
  p('fixture.dart:47:6 ctrl_2');
  String a = "c10";
  String b = "c20";
  final u = sourceString();
  [a, b] = [b, a];
  sinkString(a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assignvar_swap': flow_assignvar_swap, 'flow_assignvar_swap_string': flow_assignvar_swap_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
