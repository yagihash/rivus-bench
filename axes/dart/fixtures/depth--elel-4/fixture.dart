import 'package:rivus_bench_rt/rt.dart';

// depth--elel-4: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = <String, List<Map<String, List<int>>>>{'k': [{'a': [20, 30]}]};
  m['k']![0]['a']![0] = source();
  sink(m['k']![0]['a']![0]);
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final m = <String, List<Map<String, List<int>>>>{'k': [{'a': [20, 30]}]};
  m['k']![0]['a']![0] = source();
  sink(m['k']![0]['a']![1]);
}

void flow_string() {
  p('fixture.dart:19:6 flow_string');
  final m = <String, List<Map<String, List<String>>>>{'k': [{'a': ['c20', 'c30']}]};
  m['k']![0]['a']![0] = sourceString();
  sinkString(m['k']![0]['a']![0]);
}

void ctrl_string() {
  p('fixture.dart:26:6 ctrl_string');
  final m = <String, List<Map<String, List<String>>>>{'k': [{'a': ['c20', 'c30']}]};
  m['k']![0]['a']![0] = sourceString();
  sinkString(m['k']![0]['a']![1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
