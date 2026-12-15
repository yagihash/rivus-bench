import 'package:rivus_bench_rt/rt.dart';

// combo--elem-field-mapval: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {20: source()};
  sink(m.entries.first.value);
}

void ctrl_int() {
  p('fixture.dart:11:6 ctrl_int');
  final m = {20: source()};
  sink(m.entries.first.key);
}

void flow_string() {
  p('fixture.dart:17:6 flow_string');
  final m = {'c20': sourceString()};
  sinkString(m.entries.first.value);
}

void ctrl_string() {
  p('fixture.dart:23:6 ctrl_string');
  final m = {'c20': sourceString()};
  sinkString(m.entries.first.key);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
