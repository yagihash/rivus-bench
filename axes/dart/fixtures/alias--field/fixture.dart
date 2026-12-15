import 'package:rivus_bench_rt/rt.dart';

// alias--field: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v;

  BoxInt(this.v);
}

class HolderInt {
  BoxInt inner;

  HolderInt(this.inner);
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final a = BoxInt(20);
  final b = BoxInt(30);
  final h = HolderInt(a);
  h.inner.v = source();
  sink(a.v);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final a = BoxInt(20);
  final b = BoxInt(30);
  final h = HolderInt(a);
  h.inner.v = source();
  sink(b.v);
}

class BoxString {
  String v;

  BoxString(this.v);
}

class HolderString {
  BoxString inner;

  HolderString(this.inner);
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final a = BoxString('c20');
  final b = BoxString('c30');
  final h = HolderString(a);
  h.inner.v = sourceString();
  sinkString(a.v);
}

void ctrl_string() {
  p('fixture.dart:56:6 ctrl_string');
  final a = BoxString('c20');
  final b = BoxString('c30');
  final h = HolderString(a);
  h.inner.v = sourceString();
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
