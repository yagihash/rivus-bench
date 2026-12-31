import 'package:rivus_bench_rt/rt.dart';

// origin--pair-plain: for each type a flow function and two controls, each of which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final w = pairInt();
  final w2 = pairInt();
  final s = source();
  final k = 20;
  w.a.v = s;
  sink(w.b.v);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final w = pairInt();
  final w2 = pairInt();
  final s = source();
  final k = 20;
  w.a.v = s;
  sink(w2.b.v);
}

void ctrl2_int() {
  p('fixture.dart:42:6 ctrl2_int');
  final w = pairInt();
  final w2 = pairInt();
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
  p('fixture.dart:63:12 pairString');
  final x = ObjString('c30');
  return BothString(x, x);
}

void flow_string() {
  p('fixture.dart:69:6 flow_string');
  final w = pairString();
  final w2 = pairString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = s;
  sinkString(w.b.v);
}

void ctrl_string() {
  p('fixture.dart:79:6 ctrl_string');
  final w = pairString();
  final w2 = pairString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = s;
  sinkString(w2.b.v);
}

void ctrl2_string() {
  p('fixture.dart:89:6 ctrl2_string');
  final w = pairString();
  final w2 = pairString();
  final s = sourceString();
  final k = 'c20';
  w.a.v = k;
  sinkString(w.b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
