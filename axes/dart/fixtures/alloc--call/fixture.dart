import 'package:rivus_bench_rt/rt.dart';

// alloc--call: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v = 30;
}

BoxInt makeInt(int v) {
  p('fixture.dart:9:8 makeInt');
  final o = BoxInt();
  o.v = v;
  return o;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final a = makeInt(source());
  final b = makeInt(20);
  sink(a.v);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final a = makeInt(source());
  final b = makeInt(20);
  sink(b.v);
}

class BoxString {
  String v = 'c30';
}

BoxString makeString(String v) {
  p('fixture.dart:34:11 makeString');
  final o = BoxString();
  o.v = v;
  return o;
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final a = makeString(sourceString());
  final b = makeString('c20');
  sinkString(a.v);
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final a = makeString(sourceString());
  final b = makeString('c20');
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
