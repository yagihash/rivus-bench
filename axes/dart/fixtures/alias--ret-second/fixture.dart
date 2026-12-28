import 'package:rivus_bench_rt/rt.dart';

// alias--ret-second: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int a;

  ObjInt(this.a);
}

class TwoInt {
  final ObjInt first;
  final ObjInt second;

  TwoInt(this.first, this.second);

  (ObjInt, ObjInt) pair() {
    p('fixture.dart:17:20 TwoInt.pair');
    return (first, second);
  }
}

void flow_int() {
  p('fixture.dart:23:6 flow_int');
  final h = TwoInt(ObjInt(20), ObjInt(30));
  final (_, q) = h.pair();
  q.a = source();
  sink(h.second.a);
}

void ctrl_int() {
  p('fixture.dart:31:6 ctrl_int');
  final h = TwoInt(ObjInt(20), ObjInt(30));
  final (q, _) = h.pair();
  q.a = source();
  sink(h.second.a);
}

class ObjString {
  String a;

  ObjString(this.a);
}

class TwoString {
  final ObjString first;
  final ObjString second;

  TwoString(this.first, this.second);

  (ObjString, ObjString) pair() {
    p('fixture.dart:51:26 TwoString.pair');
    return (first, second);
  }
}

void flow_string() {
  p('fixture.dart:57:6 flow_string');
  final h = TwoString(ObjString('c20'), ObjString('c30'));
  final (_, q) = h.pair();
  q.a = sourceString();
  sinkString(h.second.a);
}

void ctrl_string() {
  p('fixture.dart:65:6 ctrl_string');
  final h = TwoString(ObjString('c20'), ObjString('c30'));
  final (q, _) = h.pair();
  q.a = sourceString();
  sinkString(h.second.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
