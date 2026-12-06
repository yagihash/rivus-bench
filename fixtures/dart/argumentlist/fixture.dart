import 'package:rivus_bench_rt/rt.dart';

// The arguments are evaluated in the order written, also when the names are in another order.
int n(int v) {
  p('fixture.dart:4:5 n');
  t(v);
  return v;
}

int box({int w = 1, int h = 2}) {
  p('fixture.dart:10:5 box');
  t(5);
  return w * h;
}

int pair(int a, int b) {
  p('fixture.dart:16:5 pair');
  t(6);
  return a - b;
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var r = pair(
    n(2),
    n(3),
  );
  if (d()) {
    r = pair(4, 5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first(int a, int b) {
  p('fixture.dart:37:5 sum2flow_first');
  return a + b;
}

void flow_first() {
  p('fixture.dart:42:6 flow_first');
  final u = 30;
  final a = source();
  final b = 20;
  final r = sum2flow_first(a, b);
  sink(r);
}

int sum2flow_second(int a, int b) {
  p('fixture.dart:51:5 sum2flow_second');
  return a + b;
}

void flow_second() {
  p('fixture.dart:56:6 flow_second');
  final u = 30;
  final a = 10;
  final b = source();
  final r = sum2flow_second(a, b);
  sink(r);
}

String sum2flow_first_string(String a, String b) {
  p('fixture.dart:65:8 sum2flow_first_string');
  return a + b;
}

void flow_first_string() {
  p('fixture.dart:70:6 flow_first_string');
  final u = "c30";
  final a = sourceString();
  final b = "c20";
  final r = sum2flow_first_string(a, b);
  sinkString(r);
}

String sum2flow_second_string(String a, String b) {
  p('fixture.dart:79:8 sum2flow_second_string');
  return a + b;
}

void flow_second_string() {
  p('fixture.dart:84:6 flow_second_string');
  final u = "c30";
  final a = "c10";
  final b = sourceString();
  final r = sum2flow_second_string(a, b);
  sinkString(r);
}

int sum2ctrl_1(int a, int b) {
  p('fixture.dart:93:5 sum2ctrl_1');
  return a + b;
}

void ctrl_1() {
  p('fixture.dart:98:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1(a, b);
  sink(r);
}

String sum2ctrl_2(String a, String b) {
  p('fixture.dart:107:8 sum2ctrl_2');
  return a + b;
}

void ctrl_2() {
  p('fixture.dart:112:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2(a, b);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first': flow_first, 'flow_second': flow_second, 'flow_first_string': flow_first_string, 'flow_second_string': flow_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
