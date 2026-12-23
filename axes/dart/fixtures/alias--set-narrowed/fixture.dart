import 'package:rivus_bench_rt/rt.dart';

// alias--set-narrowed: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  int rest;

  ObjInt(this.val, this.rest);
}

void markInt<E>(E x, int v) {
  p('fixture.dart:12:6 markInt');
  if (x is ObjInt) {
    x.val = v;
  }
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final a = ObjInt(20, 30);
  markInt(a, source());
  sink(a.val);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final a = ObjInt(20, 30);
  markInt(a, source());
  sink(a.rest);
}

class ObjString {
  String val;
  String rest;

  ObjString(this.val, this.rest);
}

void markString<E>(E x, String v) {
  p('fixture.dart:40:6 markString');
  if (x is ObjString) {
    x.val = v;
  }
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final a = ObjString('c20', 'c30');
  markString(a, sourceString());
  sinkString(a.val);
}

void ctrl_string() {
  p('fixture.dart:54:6 ctrl_string');
  final a = ObjString('c20', 'c30');
  markString(a, sourceString());
  sinkString(a.rest);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
