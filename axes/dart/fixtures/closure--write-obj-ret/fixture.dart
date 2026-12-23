import 'package:rivus_bench_rt/rt.dart';

// closure--write-obj-ret: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);
}

void Function(int) setterInt(ObjInt o) {
  p('fixture.dart:12:20 setterInt');
  return (x) {
    p('fixture.dart:14:10 func-lit');
    o.s = x;
  };
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  final f = setterInt(o);
  final g = setterInt(q);
  f(source());
  g(20);
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:31:6 ctrl_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  final f = setterInt(o);
  final g = setterInt(q);
  f(source());
  g(20);
  sink(q.s);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);
}

void Function(String) setterString(ObjString o) {
  p('fixture.dart:49:23 setterString');
  return (x) {
    p('fixture.dart:51:10 func-lit');
    o.s = x;
  };
}

void flow_string() {
  p('fixture.dart:57:6 flow_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  final f = setterString(o);
  final g = setterString(q);
  f(sourceString());
  g('c20');
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:68:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  final f = setterString(o);
  final g = setterString(q);
  f(sourceString());
  g('c20');
  sinkString(q.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
