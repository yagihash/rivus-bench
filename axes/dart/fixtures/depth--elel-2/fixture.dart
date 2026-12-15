import 'package:rivus_bench_rt/rt.dart';

// depth--elel-2: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final xs = [[20, 30], [20, 30]];
  xs[0][0] = source();
  sink(xs[0][0]);
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final xs = [[20, 30], [20, 30]];
  xs[0][0] = source();
  sink(xs[0][1]);
}

void flow_string() {
  p('fixture.dart:19:6 flow_string');
  final xs = [['c20', 'c30'], ['c20', 'c30']];
  xs[0][0] = sourceString();
  sinkString(xs[0][0]);
}

void ctrl_string() {
  p('fixture.dart:26:6 ctrl_string');
  final xs = [['c20', 'c30'], ['c20', 'c30']];
  xs[0][0] = sourceString();
  sinkString(xs[0][1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
