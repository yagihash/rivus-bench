import 'package:rivus_bench_rt/rt.dart';

// index--mapval-list-set: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {'k': [30, 30]};
  m['k']![0] = source();
  m['k']![1] = 20;
  sink(m['k']![0]);
}

void ctrl_int() {
  p('fixture.dart:13:6 ctrl_int');
  final m = {'k': [30, 30]};
  m['k']![0] = source();
  m['k']![1] = 20;
  sink(m['k']![1]);
}

void flow_string() {
  p('fixture.dart:21:6 flow_string');
  final m = {'k': ['c30', 'c30']};
  m['k']![0] = sourceString();
  m['k']![1] = 'c20';
  sinkString(m['k']![0]);
}

void ctrl_string() {
  p('fixture.dart:29:6 ctrl_string');
  final m = {'k': ['c30', 'c30']};
  m['k']![0] = sourceString();
  m['k']![1] = 'c20';
  sinkString(m['k']![1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
