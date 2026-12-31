import 'package:rivus_bench_rt/rt.dart';

// index--mapkey-list: for each type a flow function and two controls, each of which differs from it in one line.

List<int> ksInt(Map<int, int> m) {
  p('fixture.dart:5:11 ksInt');
  return [for (final e in m.entries) e.key];
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final s = source();
  final k = 20;
  final m = {s: k};
  final m2 = {k: k};
  sink(ksInt(m).first);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = {k: s};
  final m2 = {k: k};
  sink(ksInt(m).first);
}

void ctrl2_int() {
  p('fixture.dart:28:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = {s: k};
  final m2 = {k: k};
  sink(ksInt(m2).first);
}

List<String> ksString(Map<String, String> m) {
  p('fixture.dart:37:14 ksString');
  return [for (final e in m.entries) e.key];
}

void flow_string() {
  p('fixture.dart:42:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = {s: k};
  final m2 = {k: k};
  sinkString(ksString(m).first);
}

void ctrl_string() {
  p('fixture.dart:51:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = {k: s};
  final m2 = {k: k};
  sinkString(ksString(m).first);
}

void ctrl2_string() {
  p('fixture.dart:60:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = {s: k};
  final m2 = {k: k};
  sinkString(ksString(m2).first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
