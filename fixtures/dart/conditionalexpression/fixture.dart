import 'package:rivus_bench_rt/rt.dart';

int pick(int n) {
  p('fixture.dart:3:5 pick');
  t(n);
  return n;
}

int early() {
  p('fixture.dart:9:5 early');
  if (d()) {
    t(3);
    return 1;
  }
  t(4);
  return 2;
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  final a = d()
      ? pick(2)
      : 3;
  final b = d() ? (d() ? 10 : 20) : 30;
  t(a + b);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_then() {
  p('fixture.dart:32:6 flow_then');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? source() : 20;
  sink(x);
}

void flow_else() {
  p('fixture.dart:40:6 flow_else');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : source();
  sink(x);
}

void flow_cond() {
  p('fixture.dart:48:6 flow_cond');
  final c = source();
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

void flow_then_string() {
  p('fixture.dart:56:6 flow_then_string');
  final c = 30;
  final u = "c40";
  final x = (c >= 0 && d()) ? sourceString() : "c20";
  sinkString(x);
}

void flow_else_string() {
  p('fixture.dart:64:6 flow_else_string');
  final c = 30;
  final u = "c40";
  final x = (c >= 0 && d()) ? "c10" : sourceString();
  sinkString(x);
}

void flow_cond_string() {
  p('fixture.dart:72:6 flow_cond_string');
  final c = source();
  final u = "c40";
  final x = (c >= 0 && d()) ? "c10" : "c20";
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:80:6 ctrl_1');
  final c = 30;
  final u = source();
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:88:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  final x = (c >= 0 && d()) ? "c10" : "c20";
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_then': flow_then, 'flow_else': flow_else, 'flow_cond': flow_cond, 'flow_then_string': flow_then_string, 'flow_else_string': flow_else_string, 'flow_cond_string': flow_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
