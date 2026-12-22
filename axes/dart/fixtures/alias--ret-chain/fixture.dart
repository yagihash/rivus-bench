import 'package:rivus_bench_rt/rt.dart';

// alias--ret-chain: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

ObjInt passInt(ObjInt o) {
  p('fixture.dart:11:8 passInt');
  return o;
}

ObjInt pass2Int(ObjInt o) {
  p('fixture.dart:16:8 pass2Int');
  return passInt(o);
}

ObjInt dupInt(ObjInt o) {
  p('fixture.dart:21:8 dupInt');
  return ObjInt(o.val);
}

ObjInt dup2Int(ObjInt o) {
  p('fixture.dart:26:8 dup2Int');
  return dupInt(o);
}

void flow_int() {
  p('fixture.dart:31:6 flow_int');
  final o = ObjInt(20);
  final r = pass2Int(o);
  r.val = source();
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:39:6 ctrl_int');
  final o = ObjInt(20);
  final r = dup2Int(o);
  r.val = source();
  sink(o.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

ObjString passString(ObjString o) {
  p('fixture.dart:53:11 passString');
  return o;
}

ObjString pass2String(ObjString o) {
  p('fixture.dart:58:11 pass2String');
  return passString(o);
}

ObjString dupString(ObjString o) {
  p('fixture.dart:63:11 dupString');
  return ObjString(o.val);
}

ObjString dup2String(ObjString o) {
  p('fixture.dart:68:11 dup2String');
  return dupString(o);
}

void flow_string() {
  p('fixture.dart:73:6 flow_string');
  final o = ObjString('c20');
  final r = pass2String(o);
  r.val = sourceString();
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:81:6 ctrl_string');
  final o = ObjString('c20');
  final r = dup2String(o);
  r.val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
