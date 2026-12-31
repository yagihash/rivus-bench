import 'package:rivus_bench_rt/rt.dart';

// interp--record: for each type a flow function and two controls, each of which differs from it in one line.

String oneInt(String x) {
  p('fixture.dart:5:8 oneInt');
  return x.split('!')[1];
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final s = source();
  final k = 20;
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneInt('${(a: v, b: 1)}');
  sink(int.parse(got));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final s = source();
  final k = 20;
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneInt('${(a: w, b: 1)}');
  sink(int.parse(got));
}

void ctrl2_int() {
  p('fixture.dart:30:6 ctrl2_int');
  final s = source();
  final k = 20;
  final v = 'a!$k!b';
  final w = 'a!$k!b';
  final got = oneInt('${(a: v, b: 1)}');
  sink(int.parse(got));
}

String oneString(String x) {
  p('fixture.dart:40:8 oneString');
  return x.split('!')[1];
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneString('${(a: v, b: 1)}');
  sinkString(got);
}

void ctrl_string() {
  p('fixture.dart:55:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneString('${(a: w, b: 1)}');
  sinkString(got);
}

void ctrl2_string() {
  p('fixture.dart:65:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$k!b';
  final w = 'a!$k!b';
  final got = oneString('${(a: v, b: 1)}');
  sinkString(got);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
