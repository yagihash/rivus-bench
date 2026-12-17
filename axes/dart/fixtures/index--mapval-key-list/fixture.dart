import 'package:rivus_bench_rt/rt.dart';

// index--mapval-key-list: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {'j': [source()], 'k': [20]};
  sink(m['j']![0]);
}

void ctrl_int() {
  p('fixture.dart:11:6 ctrl_int');
  final m = {'j': [source()], 'k': [20]};
  sink(m['k']![0]);
}

void flow_string() {
  p('fixture.dart:17:6 flow_string');
  final m = {'j': [sourceString()], 'k': ['c20']};
  sinkString(m['j']![0]);
}

void ctrl_string() {
  p('fixture.dart:23:6 ctrl_string');
  final m = {'j': [sourceString()], 'k': ['c20']};
  sinkString(m['k']![0]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
