import 'package:rivus_bench_rt/rt.dart';

// interp--class: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  final String v;
  final String w;
  ItInt(this.v, this.w);
  @override
  String toString() => v; // @p 23-24 fixture.dart:10:10 ItInt.toString
}

String oneInt(String x) {
  p('fixture.dart:13:8 oneInt');
  return x.split('!')[1];
}

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final s = source();
  final k = 20;
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneInt('${ItInt(v, w)}');
  sink(int.parse(got));
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final s = source();
  final k = 20;
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneInt('${ItInt(w, v)}');
  sink(int.parse(got));
}

void ctrl2_int() {
  p('fixture.dart:38:6 ctrl2_int');
  final s = source();
  final k = 20;
  final v = 'a!$k!b';
  final w = 'a!$k!b';
  final got = oneInt('${ItInt(v, w)}');
  sink(int.parse(got));
}

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
  @override
  String toString() => v; // @p 23-24 fixture.dart:53:10 ItString.toString
}

String oneString(String x) {
  p('fixture.dart:56:8 oneString');
  return x.split('!')[1];
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneString('${ItString(v, w)}');
  sinkString(got);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$s!b';
  final w = 'a!$k!b';
  final got = oneString('${ItString(w, v)}');
  sinkString(got);
}

void ctrl2_string() {
  p('fixture.dart:81:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final v = 'a!$k!b';
  final w = 'a!$k!b';
  final got = oneString('${ItString(v, w)}');
  sinkString(got);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
