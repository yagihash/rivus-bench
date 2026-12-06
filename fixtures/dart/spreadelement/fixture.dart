import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // `...` needs a list, `...?` takes a null and adds nothing; the operand is evaluated either way.
  final l = [
    m2(),
    ...ls3(),
    ...?ln4(),
    m5(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:19:5 m2');
  t(2);
  return 2;
}

int m5() {
  p('fixture.dart:25:5 m5');
  t(5);
  return 5;
}

List<int> ls3() {
  p('fixture.dart:31:11 ls3');
  t(3);
  return [30, 31];
}

List<int>? ln4() {
  p('fixture.dart:37:12 ln4');
  t(4);
  return d() ? null : [40];
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_spread_all() {
  p('fixture.dart:45:6 flow_spread_all');
  final a = [source()];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void flow_spread_aware() {
  p('fixture.dart:54:6 flow_spread_aware');
  final a = [10];
  final b = [source()];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void flow_spread_all_string() {
  p('fixture.dart:63:6 flow_spread_all_string');
  final a = [sourceString()];
  final b = ["c20"];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

void flow_spread_aware_string() {
  p('fixture.dart:72:6 flow_spread_aware_string');
  final a = ["c10"];
  final b = [sourceString()];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

void ctrl_1() {
  p('fixture.dart:81:6 ctrl_1');
  final a = [10];
  final b = [20];
  final u = source();
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctrl_2() {
  p('fixture.dart:90:6 ctrl_2');
  final a = ["c10"];
  final b = ["c20"];
  final u = sourceString();
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all': flow_spread_all, 'flow_spread_aware': flow_spread_aware, 'flow_spread_all_string': flow_spread_all_string, 'flow_spread_aware_string': flow_spread_aware_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
