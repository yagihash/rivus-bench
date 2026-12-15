import 'package:rivus_bench_rt/rt.dart';

// combo--inst-field: for each type a flow function and its control, which differs from it in one line.

class StInt {
  int f = 30;
}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final a = StInt();
  final b = StInt();
  a.f = source();
  b.f = 20;
  sink(a.f);
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final a = StInt();
  final b = StInt();
  a.f = source();
  b.f = 20;
  sink(b.f);
}

class StString {
  String f = 'c30';
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  final a = StString();
  final b = StString();
  a.f = sourceString();
  b.f = 'c20';
  sinkString(a.f);
}

void ctrl_string() {
  p('fixture.dart:40:6 ctrl_string');
  final a = StString();
  final b = StString();
  a.f = sourceString();
  b.f = 'c20';
  sinkString(b.f);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
