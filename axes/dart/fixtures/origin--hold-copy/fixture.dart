import 'package:rivus_bench_rt/rt.dart';

// origin--hold-copy: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class CInt {
  ObjInt o;
  CInt(this.o);
}

CInt mkcInt(ObjInt o) {
  p('fixture.dart:15:6 mkcInt');
  final x = ObjInt(o.a);
  return CInt(x);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkcInt(o);
  c.o.a = s;
  sink(c.o.a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkcInt(o);
  c.o.a = s;
  sink(o.a);
}

void ctrl2_int() {
  p('fixture.dart:43:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkcInt(o);
  c.o.a = k;
  sink(c.o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class CString {
  ObjString o;
  CString(this.o);
}

CString mkcString(ObjString o) {
  p('fixture.dart:64:9 mkcString');
  final x = ObjString(o.a);
  return CString(x);
}

void flow_string() {
  p('fixture.dart:70:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkcString(o);
  c.o.a = s;
  sinkString(c.o.a);
}

void ctrl_string() {
  p('fixture.dart:81:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkcString(o);
  c.o.a = s;
  sinkString(o.a);
}

void ctrl2_string() {
  p('fixture.dart:92:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkcString(o);
  c.o.a = k;
  sinkString(c.o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
