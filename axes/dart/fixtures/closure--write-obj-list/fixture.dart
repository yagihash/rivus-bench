import 'package:rivus_bench_rt/rt.dart';

// closure--write-obj-list: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);
}

void runInt(ObjInt o, int a) {
  p('fixture.dart:12:6 runInt');
  final fs = <void Function(int)>[(x) {
    p('fixture.dart:14:35 func-lit');
    o.s = x;
  }];
  fs[0](a);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  runInt(o, source());
  runInt(q, 20);
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:30:6 ctrl_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  runInt(o, source());
  runInt(q, 20);
  sink(q.s);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);
}

void runString(ObjString o, String a) {
  p('fixture.dart:46:6 runString');
  final fs = <void Function(String)>[(x) {
    p('fixture.dart:48:38 func-lit');
    o.s = x;
  }];
  fs[0](a);
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  runString(o, sourceString());
  runString(q, 'c20');
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:64:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  runString(o, sourceString());
  runString(q, 'c20');
  sinkString(q.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
