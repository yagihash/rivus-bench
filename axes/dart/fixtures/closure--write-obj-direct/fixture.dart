import 'package:rivus_bench_rt/rt.dart';

// closure--write-obj-direct: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);
}

void runInt(ObjInt o, int a) {
  p('fixture.dart:12:6 runInt');
  final f = (x) {
    p('fixture.dart:14:13 func-lit');
    o.s = x;
  };
  f(a);
}

void keepInt(ObjInt o, int a) {
  p('fixture.dart:21:6 keepInt');
  final f = (x) {
    p('fixture.dart:23:13 func-lit');
    o.s = x;
  };
}

void flow_int() {
  p('fixture.dart:29:6 flow_int');
  final o = ObjInt(20, 30);
  runInt(o, source());
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final o = ObjInt(20, 30);
  keepInt(o, source());
  sink(o.s);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);
}

void runString(ObjString o, String a) {
  p('fixture.dart:50:6 runString');
  final f = (x) {
    p('fixture.dart:52:13 func-lit');
    o.s = x;
  };
  f(a);
}

void keepString(ObjString o, String a) {
  p('fixture.dart:59:6 keepString');
  final f = (x) {
    p('fixture.dart:61:13 func-lit');
    o.s = x;
  };
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  final o = ObjString('c20', 'c30');
  runString(o, sourceString());
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:74:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  keepString(o, sourceString());
  sinkString(o.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
