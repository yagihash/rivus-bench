import 'package:rivus_bench_rt/rt.dart';

// alias--new-closure-check: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class HolderInt {
  void Function(int)? f;
}

ObjInt registerInt(HolderInt h) {
  p('fixture.dart:15:8 registerInt');
  final o = ObjInt(20);
  h.f = (int x) {
    p('fixture.dart:18:9 func-lit');
    o.val = x;
  };
  return o;
}

void checkInt(ObjInt o) {
  p('fixture.dart:25:6 checkInt');
  sink(o.val);
}

void flow_int() {
  p('fixture.dart:30:6 flow_int');
  final h = HolderInt();
  final k = HolderInt();
  final x = registerInt(h);
  final y = registerInt(k);
  h.f!(source());
  checkInt(x);
}

void ctrl_int() {
  p('fixture.dart:40:6 ctrl_int');
  final h = HolderInt();
  final k = HolderInt();
  final x = registerInt(h);
  final y = registerInt(k);
  h.f!(source());
  checkInt(y);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  void Function(String)? f;
}

ObjString registerString(HolderString h) {
  p('fixture.dart:60:11 registerString');
  final o = ObjString('c20');
  h.f = (String x) {
    p('fixture.dart:63:9 func-lit');
    o.val = x;
  };
  return o;
}

void checkString(ObjString o) {
  p('fixture.dart:70:6 checkString');
  sinkString(o.val);
}

void flow_string() {
  p('fixture.dart:75:6 flow_string');
  final h = HolderString();
  final k = HolderString();
  final x = registerString(h);
  final y = registerString(k);
  h.f!(sourceString());
  checkString(x);
}

void ctrl_string() {
  p('fixture.dart:85:6 ctrl_string');
  final h = HolderString();
  final k = HolderString();
  final x = registerString(h);
  final y = registerString(k);
  h.f!(sourceString());
  checkString(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
