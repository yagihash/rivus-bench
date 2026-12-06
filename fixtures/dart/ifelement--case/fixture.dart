import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // A case pattern with a guard; the else element is taken when either fails.
  final v = d() ? 3 : 0;
  final l = [
    m2(),
    if (v case > 0 when d())
      m3()
    else
      m4(),
    m5(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:22:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:28:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:34:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:40:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_case_bind() {
  p('fixture.dart:48:6 flow_case_bind');
  final c = 20;
  final u = 30;
  final a = source();
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test() {
  p('fixture.dart:58:6 flow_case_test');
  final c = source();
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind_string() {
  p('fixture.dart:68:6 flow_case_bind_string');
  final c = 20;
  final u = "c30";
  final a = sourceString();
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void flow_case_test_string() {
  p('fixture.dart:78:6 flow_case_test_string');
  final c = source();
  final u = "c30";
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctrl_1() {
  p('fixture.dart:88:6 ctrl_1');
  final c = 20;
  final u = source();
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_2() {
  p('fixture.dart:98:6 ctrl_2');
  final c = 20;
  final u = sourceString();
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_case_bind': flow_case_bind, 'flow_case_test': flow_case_test, 'flow_case_bind_string': flow_case_bind_string, 'flow_case_test_string': flow_case_test_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
