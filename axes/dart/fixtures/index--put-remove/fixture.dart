import 'package:rivus_bench_rt/rt.dart';

// index--put-remove: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final v = source();
  final m = <String, int>{};
  m['a'] = v;
  m['b'] = 20;
  sink(m.remove('a')!);
}

void ctrl_int() {
  p('fixture.dart:14:6 ctrl_int');
  final v = source();
  final m = <String, int>{};
  m['a'] = v;
  m['b'] = 20;
  sink(m.remove('b')!);
}

void flow_string() {
  p('fixture.dart:23:6 flow_string');
  final v = sourceString();
  final m = <String, String>{};
  m['a'] = v;
  m['b'] = 'c20';
  sinkString(m.remove('a')!);
}

void ctrl_string() {
  p('fixture.dart:32:6 ctrl_string');
  final v = sourceString();
  final m = <String, String>{};
  m['a'] = v;
  m['b'] = 'c20';
  sinkString(m.remove('b')!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
