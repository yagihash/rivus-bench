import 'package:rivus_bench_rt/rt.dart';

// depth--elel-3: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final xs = <Map<String, int>>[{'a': 20, 'b': 30}, {'a': 20, 'b': 30}];
  xs[0]['a'] = source();
  sink(xs[0]['a']!);
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final xs = <Map<String, int>>[{'a': 20, 'b': 30}, {'a': 20, 'b': 30}];
  xs[0]['a'] = source();
  sink(xs[0]['b']!);
}

void flow_string() {
  p('fixture.dart:19:6 flow_string');
  final xs = <Map<String, String>>[{'a': 'c20', 'b': 'c30'}, {'a': 'c20', 'b': 'c30'}];
  xs[0]['a'] = sourceString();
  sinkString(xs[0]['a']!);
}

void ctrl_string() {
  p('fixture.dart:26:6 ctrl_string');
  final xs = <Map<String, String>>[{'a': 'c20', 'b': 'c30'}, {'a': 'c20', 'b': 'c30'}];
  xs[0]['a'] = sourceString();
  sinkString(xs[0]['b']!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
