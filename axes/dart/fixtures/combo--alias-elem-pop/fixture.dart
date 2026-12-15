import 'package:rivus_bench_rt/rt.dart';

// combo--alias-elem-pop: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int f = 20;
}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final a = ObjInt();
  final b = ObjInt();
  final xs = <ObjInt>[];
  xs.add(a);
  xs.removeLast().f = source();
  sink(a.f);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final a = ObjInt();
  final b = ObjInt();
  final xs = <ObjInt>[];
  xs.add(b);
  xs.removeLast().f = source();
  sink(a.f);
}

class ObjString {
  String f = 'c20';
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final a = ObjString();
  final b = ObjString();
  final xs = <ObjString>[];
  xs.add(a);
  xs.removeLast().f = sourceString();
  sinkString(a.f);
}

void ctrl_string() {
  p('fixture.dart:43:6 ctrl_string');
  final a = ObjString();
  final b = ObjString();
  final xs = <ObjString>[];
  xs.add(b);
  xs.removeLast().f = sourceString();
  sinkString(a.f);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
