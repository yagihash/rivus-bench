import 'package:rivus_bench_rt/rt.dart';

// overwrite--local: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  var x = source();
  final y = x;
  x = 20;
  sink(y);
}

void ctrl_int() {
  p('fixture.dart:13:6 ctrl_int');
  var x = source();
  final y = x;
  x = 20;
  sink(x);
}

void flow_string() {
  p('fixture.dart:21:6 flow_string');
  var x = sourceString();
  final y = x;
  x = 'c20';
  sinkString(y);
}

void ctrl_string() {
  p('fixture.dart:29:6 ctrl_string');
  var x = sourceString();
  final y = x;
  x = 'c20';
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
