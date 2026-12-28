import 'package:rivus_bench_rt/rt.dart';

// index--put-entry: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final v = source();
  final m = <String, int>{};
  m['a'] = v;
  m['b'] = 20;
  sink(m.putIfAbsent('a', () => 30)); // @p 32-34 fixture.dart:11:27 func-lit
}

void ctrl_int() {
  p('fixture.dart:14:6 ctrl_int');
  final v = source();
  final m = <String, int>{};
  m['a'] = v;
  m['b'] = 20;
  sink(m.putIfAbsent('b', () => 30)); // @p 32-34 fixture.dart:20:27 func-lit
}

void flow_string() {
  p('fixture.dart:23:6 flow_string');
  final v = sourceString();
  final m = <String, String>{};
  m['a'] = v;
  m['b'] = 'c20';
  sinkString(m.putIfAbsent('a', () => 'c30')); // @p 38-43 fixture.dart:29:33 func-lit
}

void ctrl_string() {
  p('fixture.dart:32:6 ctrl_string');
  final v = sourceString();
  final m = <String, String>{};
  m['a'] = v;
  m['b'] = 'c20';
  sinkString(m.putIfAbsent('b', () => 'c30')); // @p 38-43 fixture.dart:38:33 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
