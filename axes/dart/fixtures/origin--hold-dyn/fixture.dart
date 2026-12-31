import 'package:rivus_bench_rt/rt.dart';

// origin--hold-dyn: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  int v;
  ItInt(this.v);
}

class DInt {
  DInt(this.x);
  dynamic x;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final o = ItInt(30);
  final o2 = ItInt(30);
  final s = source();
  final k = 20;
  final c = DInt(o);
  c.x.v = s;
  sink(o.v);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final o = ItInt(30);
  final o2 = ItInt(30);
  final s = source();
  final k = 20;
  final c = DInt(o);
  c.x.v = s;
  sink(o2.v);
}

void ctrl2_int() {
  p('fixture.dart:37:6 ctrl2_int');
  final o = ItInt(30);
  final o2 = ItInt(30);
  final s = source();
  final k = 20;
  final c = DInt(o);
  c.x.v = k;
  sink(o.v);
}

class ItString {
  String v;
  ItString(this.v);
}

class DString {
  DString(this.x);
  dynamic x;
}

void flow_string() {
  p('fixture.dart:58:6 flow_string');
  final o = ItString('c30');
  final o2 = ItString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = DString(o);
  c.x.v = s;
  sinkString(o.v);
}

void ctrl_string() {
  p('fixture.dart:69:6 ctrl_string');
  final o = ItString('c30');
  final o2 = ItString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = DString(o);
  c.x.v = s;
  sinkString(o2.v);
}

void ctrl2_string() {
  p('fixture.dart:80:6 ctrl2_string');
  final o = ItString('c30');
  final o2 = ItString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = DString(o);
  c.x.v = k;
  sinkString(o.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
