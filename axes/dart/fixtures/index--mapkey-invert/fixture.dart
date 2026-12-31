import 'package:rivus_bench_rt/rt.dart';

// index--mapkey-invert: for each type a flow function and two controls, each of which differs from it in one line.

Map<int, int> invertInt(Map<int, int> m) {
  p('fixture.dart:5:15 invertInt');
  return {for (final e in m.entries) e.value: e.key};
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final s = source();
  final k = 20;
  final m = {s: k};
  sink(invertInt(m).values.first);
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = {k: s};
  sink(invertInt(m).values.first);
}

void ctrl2_int() {
  p('fixture.dart:26:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = {s: k};
  sink(invertInt(m).keys.first);
}

Map<String, String> invertString(Map<String, String> m) {
  p('fixture.dart:34:21 invertString');
  return {for (final e in m.entries) e.value: e.key};
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = {s: k};
  sinkString(invertString(m).values.first);
}

void ctrl_string() {
  p('fixture.dart:47:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = {k: s};
  sinkString(invertString(m).values.first);
}

void ctrl2_string() {
  p('fixture.dart:55:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = {s: k};
  sinkString(invertString(m).keys.first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
