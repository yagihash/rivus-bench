import 'package:rivus_bench_rt/rt.dart';

// ctx--local: for each type a flow function and its control, which differs from it in one line.

class RequestInt {
  final int v;
  RequestInt(this.v);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final a = RequestInt(source());
  final b = RequestInt(20);
  sink(a.v);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final a = RequestInt(source());
  final b = RequestInt(20);
  sink(b.v);
}

class RequestString {
  final String v;
  RequestString(this.v);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final a = RequestString(sourceString());
  final b = RequestString('c20');
  sinkString(a.v);
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  final a = RequestString(sourceString());
  final b = RequestString('c20');
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
