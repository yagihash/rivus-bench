import 'package:rivus_bench_rt/rt.dart';

// bystander--list-alone: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final l = [source()];
  final m = [20];
  sink(l.cast<int>().first);
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final l = [source()];
  final m = [20];
  sink(m.cast<int>().first);
}

void flow_string() {
  p('fixture.dart:19:6 flow_string');
  final l = [sourceString()];
  final m = ['c20'];
  sinkString(l.cast<String>().first);
}

void ctrl_string() {
  p('fixture.dart:26:6 ctrl_string');
  final l = [sourceString()];
  final m = ['c20'];
  sinkString(m.cast<String>().first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
