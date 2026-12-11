import 'package:rivus_bench_rt/rt.dart';

// alloc--local: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v = 30;
}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final a = BoxInt();
  final b = BoxInt();
  a.v = source();
  b.v = 20;
  sink(a.v);
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final a = BoxInt();
  final b = BoxInt();
  a.v = source();
  b.v = 20;
  sink(b.v);
}

class BoxString {
  String v = 'c30';
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  final a = BoxString();
  final b = BoxString();
  a.v = sourceString();
  b.v = 'c20';
  sinkString(a.v);
}

void ctrl_string() {
  p('fixture.dart:40:6 ctrl_string');
  final a = BoxString();
  final b = BoxString();
  a.v = sourceString();
  b.v = 'c20';
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
