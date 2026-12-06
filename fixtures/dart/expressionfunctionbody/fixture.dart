import 'package:rivus_bench_rt/rt.dart';

int twice(int x) => x * 2; // @p 20-25 fixture.dart:3:5 twice

int sign(int x) => x > 0 ? 1 : -1; // @p 19-33 fixture.dart:5:5 sign

class Box {
  int v = 1;

  int plus(int by) => v + by; // @p 22-28 fixture.dart:10:7 Box.plus
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  t(1);
  var a = twice(2);
  if (d()) {
    a = sign(a);
  } else {
    var b = Box();
    a = b.plus(a);
  }
  // A closure with an expression body.
  var f = (int x) => x + 1; // @p 21-26 fixture.dart:24:11 func-lit
  a = f(a);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result(int v) => v; // @p 41-42 fixture.dart:31:5 giveflow_arrow_body_result

void flow_arrow_body_result() {
  p('fixture.dart:33:6 flow_arrow_body_result');
  final a = source();
  final u = 20;
  final r = giveflow_arrow_body_result(a);
  sink(r);
}

String giveflow_arrow_body_result_string(String v) => v; // @p 54-55 fixture.dart:41:8 giveflow_arrow_body_result_string

void flow_arrow_body_result_string() {
  p('fixture.dart:43:6 flow_arrow_body_result_string');
  final a = sourceString();
  final u = "c20";
  final r = giveflow_arrow_body_result_string(a);
  sinkString(r);
}

int givectrl_1(int v) => v; // @p 25-26 fixture.dart:51:5 givectrl_1

void ctrl_1() {
  p('fixture.dart:53:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = givectrl_1(a);
  sink(r);
}

String givectrl_2(String v) => v; // @p 31-32 fixture.dart:61:8 givectrl_2

void ctrl_2() {
  p('fixture.dart:63:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = givectrl_2(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result': flow_arrow_body_result, 'flow_arrow_body_result_string': flow_arrow_body_result_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
