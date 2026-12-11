import 'package:rivus_bench_rt/rt.dart';

// field--nested: for each type a flow function and its control, which differs from it in one line.

class InnerInt {
  int a = 20;
  int b = 30;
}

class OuterInt {
  final inner = InnerInt();
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final o = OuterInt();
  o.inner.a = source();
  sink(o.inner.a);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final o = OuterInt();
  o.inner.a = source();
  sink(o.inner.b);
}

class InnerString {
  String a = 'c20';
  String b = 'c30';
}

class OuterString {
  final inner = InnerString();
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final o = OuterString();
  o.inner.a = sourceString();
  sinkString(o.inner.a);
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final o = OuterString();
  o.inner.a = sourceString();
  sinkString(o.inner.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
