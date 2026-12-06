import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final l = [for (var (i, j) = (0, 3); i < j && d(); i++, j--)
        m2() + i,
    m3(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:16:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:22:5 m3');
  t(3);
  return 3;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_for_pattern_bind() {
  p('fixture.dart:30:6 flow_for_pattern_bind');
  final u = 20;
  final a = source();
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void flow_for_pattern_bind_string() {
  p('fixture.dart:38:6 flow_for_pattern_bind_string');
  final u = "c20";
  final a = sourceString();
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

void ctrl_1() {
  p('fixture.dart:46:6 ctrl_1');
  final u = source();
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctrl_2() {
  p('fixture.dart:54:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_pattern_bind': flow_for_pattern_bind, 'flow_for_pattern_bind_string': flow_for_pattern_bind_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
