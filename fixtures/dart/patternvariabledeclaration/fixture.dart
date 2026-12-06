import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var (a, b) = (d() ? 1 : 2, 5);
  if (a == 1) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_patdecl_second() {
  p('fixture.dart:17:6 flow_patdecl_second');
  final a = 10;
  final b = source();
  var (c, e) = (a, b);
  final u = 30;
  sink(e);
}

void flow_patdecl_second_string() {
  p('fixture.dart:26:6 flow_patdecl_second_string');
  final a = "c10";
  final b = sourceString();
  var (c, e) = (a, b);
  final u = "c30";
  sinkString(e);
}

void ctrl_1() {
  p('fixture.dart:35:6 ctrl_1');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = source();
  sink(e);
}

void ctrl_2() {
  p('fixture.dart:44:6 ctrl_2');
  final a = "c10";
  final b = "c20";
  var (c, e) = (a, b);
  final u = sourceString();
  sinkString(e);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patdecl_second': flow_patdecl_second, 'flow_patdecl_second_string': flow_patdecl_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
