import 'package:rivus_bench_rt/rt.dart';

// closure--write-obj-arg: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);
}

void eachInt(int a, void Function(int) f) {
  p('fixture.dart:12:6 eachInt');
  f(a);
}

void runInt(ObjInt o, int a) {
  p('fixture.dart:17:6 runInt');
  eachInt(a, (x) {
    p('fixture.dart:19:14 func-lit');
    o.s = x;
  });
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final o = ObjInt(20, 30);
  runInt(o, source());
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final o = ObjInt(20, 30);
  runInt(o, source());
  sink(o.w);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);
}

void eachString(String a, void Function(String) f) {
  p('fixture.dart:46:6 eachString');
  f(a);
}

void runString(ObjString o, String a) {
  p('fixture.dart:51:6 runString');
  eachString(a, (x) {
    p('fixture.dart:53:17 func-lit');
    o.s = x;
  });
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final o = ObjString('c20', 'c30');
  runString(o, sourceString());
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:66:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  runString(o, sourceString());
  sinkString(o.w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
