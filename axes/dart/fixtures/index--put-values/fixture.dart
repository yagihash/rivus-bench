import 'package:rivus_bench_rt/rt.dart';

// index--put-values: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final m = <String, int>{};
  final n = <String, int>{};
  m['a'] = source();
  n['a'] = 20;
  for (final x in m.values) {
    sink(x);
  }
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  final m = <String, int>{};
  final n = <String, int>{};
  m['a'] = source();
  n['a'] = 20;
  for (final x in n.values) {
    sink(x);
  }
}

void flow_string() {
  p('fixture.dart:27:6 flow_string');
  final m = <String, String>{};
  final n = <String, String>{};
  m['a'] = sourceString();
  n['a'] = 'c20';
  for (final x in m.values) {
    sinkString(x);
  }
}

void ctrl_string() {
  p('fixture.dart:38:6 ctrl_string');
  final m = <String, String>{};
  final n = <String, String>{};
  m['a'] = sourceString();
  n['a'] = 'c20';
  for (final x in n.values) {
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
