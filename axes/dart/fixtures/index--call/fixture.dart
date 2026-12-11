import 'package:rivus_bench_rt/rt.dart';

// index--call: for each type a flow function and its control, which differs from it in one line.

void putInt(List<int> l, int v) {
  p('fixture.dart:5:6 putInt');
  l[0] = v;
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final l = [20, 30];
  putInt(l, source());
  sink(l[0]);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final l = [20, 30];
  putInt(l, source());
  sink(l[1]);
}

void putString(List<String> l, String v) {
  p('fixture.dart:24:6 putString');
  l[0] = v;
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final l = ['c20', 'c30'];
  putString(l, sourceString());
  sinkString(l[0]);
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  final l = ['c20', 'c30'];
  putString(l, sourceString());
  sinkString(l[1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
