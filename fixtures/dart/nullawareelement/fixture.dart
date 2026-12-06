import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // `?e` adds the value only if it is not null; the operand is evaluated either way.
  final l = [
    m2(),
    ?n3(),
    m4(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:18:5 m2');
  t(2);
  return 2;
}

int m4() {
  p('fixture.dart:24:5 m4');
  t(4);
  return 4;
}

int? n3() {
  p('fixture.dart:30:6 n3');
  t(3);
  return d() ? null : 30;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_null_aware_elem() {
  p('fixture.dart:38:6 flow_null_aware_elem');
  final c = 20;
  final u = 30;
  final a = source();
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void flow_null_aware_cond() {
  p('fixture.dart:48:6 flow_null_aware_cond');
  final c = source();
  final u = 30;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void flow_null_aware_elem_string() {
  p('fixture.dart:58:6 flow_null_aware_elem_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final String? n = c >= 0 && d() ? a : null;
  final l = ["", ?n];
  sinkString(l.last);
}

void flow_null_aware_cond_string() {
  p('fixture.dart:68:6 flow_null_aware_cond_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final String? n = c >= 0 && d() ? a : null;
  final l = ["", ?n];
  sinkString(l.last);
}

void ctrl_1() {
  p('fixture.dart:78:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctrl_2() {
  p('fixture.dart:88:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final String? n = c >= 0 && d() ? a : null;
  final l = ["", ?n];
  sinkString(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_elem': flow_null_aware_elem, 'flow_null_aware_cond': flow_null_aware_cond, 'flow_null_aware_elem_string': flow_null_aware_elem_string, 'flow_null_aware_cond_string': flow_null_aware_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
