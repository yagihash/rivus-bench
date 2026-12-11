import 'package:rivus_bench_rt/rt.dart';

// ctx--call: for each type a flow function and its control, which differs from it in one line.

class RequestInt {
  final int v;
  RequestInt(this.v);
}

int valueOfInt(RequestInt r) {
  p('fixture.dart:10:5 valueOfInt');
  return r.v;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final a = RequestInt(source());
  final b = RequestInt(20);
  final r = valueOfInt(a);
  sink(r);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final a = RequestInt(source());
  final b = RequestInt(20);
  final r = valueOfInt(b);
  sink(r);
}

class RequestString {
  final String v;
  RequestString(this.v);
}

String valueOfString(RequestString r) {
  p('fixture.dart:36:8 valueOfString');
  return r.v;
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final a = RequestString(sourceString());
  final b = RequestString('c20');
  final r = valueOfString(a);
  sinkString(r);
}

void ctrl_string() {
  p('fixture.dart:49:6 ctrl_string');
  final a = RequestString(sourceString());
  final b = RequestString('c20');
  final r = valueOfString(b);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
