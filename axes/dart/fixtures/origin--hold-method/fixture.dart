import 'package:rivus_bench_rt/rt.dart';

// origin--hold-method: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class CInt {
  ObjInt o;
  CInt(this.o);

  void set(int v) {
    p('fixture.dart:14:8 CInt.set');
    o.a = v;
  }
}

CInt mkInt(ObjInt o) {
  p('fixture.dart:20:6 mkInt');
  return CInt(o);
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.set(s);
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.set(s);
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:47:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final c = mkInt(o);
  c.set(k);
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class CString {
  ObjString o;
  CString(this.o);

  void set(String v) {
    p('fixture.dart:67:8 CString.set');
    o.a = v;
  }
}

CString mkString(ObjString o) {
  p('fixture.dart:73:9 mkString');
  return CString(o);
}

void flow_string() {
  p('fixture.dart:78:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.set(s);
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:89:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.set(s);
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:100:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(o);
  c.set(k);
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
