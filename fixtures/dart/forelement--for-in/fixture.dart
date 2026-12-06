import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final xs = [1, 2];
  final l = [for (var x in xs)
        if (d())
          m2() + x,
    m3(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:18:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:24:5 m3');
  t(3);
  return 3;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_for_in_elem() {
  p('fixture.dart:32:6 flow_for_in_elem');
  final c = 20;
  final u = 30;
  final a = source();
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_cond() {
  p('fixture.dart:42:6 flow_for_in_cond');
  final c = source();
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void flow_for_in_elem_string() {
  p('fixture.dart:52:6 flow_for_in_elem_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

void flow_for_in_cond_string() {
  p('fixture.dart:62:6 flow_for_in_cond_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

void ctrl_1() {
  p('fixture.dart:72:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctrl_2() {
  p('fixture.dart:82:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem': flow_for_in_elem, 'flow_for_in_cond': flow_for_in_cond, 'flow_for_in_elem_string': flow_for_in_elem_string, 'flow_for_in_cond_string': flow_for_in_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
