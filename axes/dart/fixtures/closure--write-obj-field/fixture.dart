import 'package:rivus_bench_rt/rt.dart';

// closure--write-obj-field: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);
}

class HolderInt {
  void Function(int) f;

  HolderInt(this.f);
}

void runInt(ObjInt o, int a) {
  p('fixture.dart:18:6 runInt');
  final h = HolderInt((x) {
    p('fixture.dart:20:23 func-lit');
    o.s = x;
  });
  h.f(a);
}

void keepInt(ObjInt o, int a) {
  p('fixture.dart:27:6 keepInt');
  final h = HolderInt((x) {
    p('fixture.dart:29:23 func-lit');
    o.s = x;
  });
}

void flow_int() {
  p('fixture.dart:35:6 flow_int');
  final o = ObjInt(20, 30);
  runInt(o, source());
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:42:6 ctrl_int');
  final o = ObjInt(20, 30);
  keepInt(o, source());
  sink(o.s);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);
}

class HolderString {
  void Function(String) f;

  HolderString(this.f);
}

void runString(ObjString o, String a) {
  p('fixture.dart:62:6 runString');
  final h = HolderString((x) {
    p('fixture.dart:64:26 func-lit');
    o.s = x;
  });
  h.f(a);
}

void keepString(ObjString o, String a) {
  p('fixture.dart:71:6 keepString');
  final h = HolderString((x) {
    p('fixture.dart:73:26 func-lit');
    o.s = x;
  });
}

void flow_string() {
  p('fixture.dart:79:6 flow_string');
  final o = ObjString('c20', 'c30');
  runString(o, sourceString());
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:86:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  keepString(o, sourceString());
  sinkString(o.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
