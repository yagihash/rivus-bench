import 'package:rivus_bench_rt/rt.dart';

// origin--pair-outer: for each type a flow function and two controls, each of which differs from it in one line.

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

class OuterInt {
  final BothInt p;
  OuterInt(this.p);
}

OuterInt wrapInt() => OuterInt(pairInt()); // @p 22-41 fixture.dart:27:10 wrapInt

void flow_int() {
  p('fixture.dart:29:6 flow_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.p.a.v = s;
  sink(w.p.b.v);
}

void ctrl_int() {
  p('fixture.dart:39:6 ctrl_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.p.a.v = s;
  sink(w2.p.b.v);
}

void ctrl2_int() {
  p('fixture.dart:49:6 ctrl2_int');
  final w = wrapInt();
  final w2 = wrapInt();
  final s = source();
  final k = 20;
  w.p.a.v = k;
  sink(w.p.b.v);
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
  p('fixture.dart:70:12 pairString');
  final x = ObjString('c30');
  return BothString(x, x);
}

class OuterString {
  final BothString p;
  OuterString(this.p);
}

OuterString wrapString() => OuterString(pairString()); // @p 28-53 fixture.dart:81:13 wrapString

void flow_string() {
  p('fixture.dart:83:6 flow_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.p.a.v = s;
  sinkString(w.p.b.v);
}

void ctrl_string() {
  p('fixture.dart:93:6 ctrl_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.p.a.v = s;
  sinkString(w2.p.b.v);
}

void ctrl2_string() {
  p('fixture.dart:103:6 ctrl2_string');
  final w = wrapString();
  final w2 = wrapString();
  final s = sourceString();
  final k = 'c20';
  w.p.a.v = k;
  sinkString(w.p.b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
