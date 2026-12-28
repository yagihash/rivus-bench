import 'package:rivus_bench_rt/rt.dart';

// bystander--iter-alone: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = {'a': source()};
  final n = {'a': 20};
  for (final e in m.entries) {
    sink(e.value);
  }
}

void ctrl_int() {
  p('fixture.dart:14:6 ctrl_int');
  final m = {'a': source()};
  final n = {'a': 20};
  for (final e in n.entries) {
    sink(e.value);
  }
}

void flow_string() {
  p('fixture.dart:23:6 flow_string');
  final m = {'a': sourceString()};
  final n = {'a': 'c20'};
  for (final e in m.entries) {
    sinkString(e.value);
  }
}

void ctrl_string() {
  p('fixture.dart:32:6 ctrl_string');
  final m = {'a': sourceString()};
  final n = {'a': 'c20'};
  for (final e in n.entries) {
    sinkString(e.value);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
