import 'package:rivus_bench_rt/rt.dart';

// alias--ret-other: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

ObjInt passInt(ObjInt o) {
  p('fixture.dart:11:8 passInt');
  return o;
}

ObjInt otherInt(ObjInt o) {
  p('fixture.dart:16:8 otherInt');
  return ObjInt(o.val);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final o = ObjInt(20);
  final p = passInt(o);
  p.val = source();
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final o = ObjInt(20);
  final p = otherInt(o);
  p.val = source();
  sink(o.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

ObjString passString(ObjString o) {
  p('fixture.dart:43:11 passString');
  return o;
}

ObjString otherString(ObjString o) {
  p('fixture.dart:48:11 otherString');
  return ObjString(o.val);
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  final o = ObjString('c20');
  final p = passString(o);
  p.val = sourceString();
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:61:6 ctrl_string');
  final o = ObjString('c20');
  final p = otherString(o);
  p.val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
