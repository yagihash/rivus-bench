import 'package:rivus_bench_rt/rt.dart';

// alias--ret-check: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

ObjInt passInt(ObjInt o) {
  p('fixture.dart:11:8 passInt');
  return o;
}

ObjInt dupInt(ObjInt o) {
  p('fixture.dart:16:8 dupInt');
  return ObjInt(o.val);
}

void checkInt(ObjInt o) {
  p('fixture.dart:21:6 checkInt');
  sink(o.val);
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final o = ObjInt(20);
  final p = passInt(o);
  p.val = source();
  checkInt(o);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final o = ObjInt(20);
  final p = dupInt(o);
  p.val = source();
  checkInt(o);
}

class ObjString {
  String val;

  ObjString(this.val);
}

ObjString passString(ObjString o) {
  p('fixture.dart:48:11 passString');
  return o;
}

ObjString dupString(ObjString o) {
  p('fixture.dart:53:11 dupString');
  return ObjString(o.val);
}

void checkString(ObjString o) {
  p('fixture.dart:58:6 checkString');
  sinkString(o.val);
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final o = ObjString('c20');
  final p = passString(o);
  p.val = sourceString();
  checkString(o);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final o = ObjString('c20');
  final p = dupString(o);
  p.val = sourceString();
  checkString(o);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
