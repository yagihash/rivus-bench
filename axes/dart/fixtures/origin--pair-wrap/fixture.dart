import 'package:rivus_bench_rt/rt.dart';

// origin--pair-wrap: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int v;
  ObjInt(this.v);
}

class BothInt {
  final ObjInt a;
  final ObjInt b;
  BothInt(this.a, this.b);
}

BothInt pairInt() {
  p('fixture.dart:16:9 pairInt');
  final x = ObjInt(30);
  return BothInt(x, x);
}

BothInt wrapInt() => pairInt(); // @p 21-30 fixture.dart:22:9 wrapInt

void flow_int() {
  p('fixture.dart:24:6 flow_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.a.v = s;
  sink(w.b.v);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.a.v = s;
  sink(w2.b.v);
}

void ctrl2_int() {
  p('fixture.dart:44:6 ctrl2_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.a.v = k;
  sink(w.b.v);
}

class ObjString {
  String v;
  ObjString(this.v);
}

class BothString {
  final ObjString a;
  final ObjString b;
  BothString(this.a, this.b);
}

BothString pairString() {
  p('fixture.dart:65:12 pairString');
  final x = ObjString('c30');
  return BothString(x, x);
}

BothString wrapString() => pairString(); // @p 27-39 fixture.dart:71:12 wrapString

void flow_string() {
  p('fixture.dart:73:6 flow_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = s;
  sinkString(w.b.v);
}

void ctrl_string() {
  p('fixture.dart:83:6 ctrl_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = s;
  sinkString(w2.b.v);
}

void ctrl2_string() {
  p('fixture.dart:93:6 ctrl2_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = k;
  sinkString(w.b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
