import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final l = [for (var n = 0; n < 2 && d(); n++)
        m2() + n,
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

void flow_for_3_body() {
  p('fixture.dart:30:6 flow_for_3_body');
  final u = 30;
  final a = source();
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void flow_for_3_body_second() {
  p('fixture.dart:39:6 flow_for_3_body_second');
  final u = 30;
  final a = 10;
  final b = source();
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void flow_for_3_body_string() {
  p('fixture.dart:48:6 flow_for_3_body_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void flow_for_3_body_second_string() {
  p('fixture.dart:57:6 flow_for_3_body_second_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void ctrl_1() {
  p('fixture.dart:66:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctrl_2() {
  p('fixture.dart:75:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_3_body': flow_for_3_body, 'flow_for_3_body_second': flow_for_3_body_second, 'flow_for_3_body_string': flow_for_3_body_string, 'flow_for_3_body_second_string': flow_for_3_body_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
