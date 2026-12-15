import 'package:rivus_bench_rt/rt.dart';

// combo--elem-field-mapkey: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {source(): 20};
  sink(m.entries.first.key);
}

void ctrl_int() {
  p('fixture.dart:11:6 ctrl_int');
  final m = {source(): 20};
  sink(m.entries.first.value);
}

void flow_string() {
  p('fixture.dart:17:6 flow_string');
  final m = {sourceString(): 'c20'};
  sinkString(m.entries.first.key);
}

void ctrl_string() {
  p('fixture.dart:23:6 ctrl_string');
  final m = {sourceString(): 'c20'};
  sinkString(m.entries.first.value);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
