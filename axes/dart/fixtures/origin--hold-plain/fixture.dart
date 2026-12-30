import 'package:rivus_bench_rt/rt.dart';

// origin--hold-plain: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class CInt {
  ObjInt o;
  CInt(this.o);
}

CInt mkInt(ObjInt o) {
  p('fixture.dart:15:6 mkInt');
  return CInt(o);
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.o.a = s;
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:31:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.o.a = s;
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:42:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.o.a = k;
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class CString {
  ObjString o;
  CString(this.o);
}

CString mkString(ObjString o) {
  p('fixture.dart:63:9 mkString');
  return CString(o);
}

void flow_string() {
  p('fixture.dart:68:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.o.a = s;
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:79:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.o.a = s;
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:90:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.o.a = k;
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
