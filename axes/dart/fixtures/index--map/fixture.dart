import 'package:rivus_bench_rt/rt.dart';

// index--map: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {'a': 20, 'b': 30};
  m['a'] = source();
  sink(m['a']!);
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final m = {'a': 20, 'b': 30};
  m['a'] = source();
  sink(m['b']!);
}

void flow_string() {
  p('fixture.dart:19:6 flow_string');
  final m = {'a': 'c20', 'b': 'c30'};
  m['a'] = sourceString();
  sinkString(m['a']!);
}

void ctrl_string() {
  p('fixture.dart:26:6 ctrl_string');
  final m = {'a': 'c20', 'b': 'c30'};
  m['a'] = sourceString();
  sinkString(m['b']!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
