import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final l = [
    m2(),
    if (d())
      m3(),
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

int m3() {
  p('fixture.dart:24:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:30:5 m4');
  t(4);
  return 4;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_list_first() {
  p('fixture.dart:38:6 flow_list_first');
  final u = 30;
  final a = source();
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_second() {
  p('fixture.dart:47:6 flow_list_second');
  final u = 30;
  final a = 10;
  final b = source();
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_first_string() {
  p('fixture.dart:56:6 flow_list_first_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void flow_list_second_string() {
  p('fixture.dart:65:6 flow_list_second_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctrl_1() {
  p('fixture.dart:74:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctrl_2() {
  p('fixture.dart:83:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_first': flow_list_first, 'flow_list_second': flow_list_second, 'flow_list_first_string': flow_list_first_string, 'flow_list_second_string': flow_list_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
