import 'package:rivus_bench_rt/rt.dart';

// origin--hold-both: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class CInt {
  ObjInt o;
  CInt(this.o);
}

(CInt, ObjInt) mkInt() {
  p('fixture.dart:15:16 mkInt');
  final o = ObjInt(30);
  return (CInt(o), o);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final (c, o) = mkInt();
  final (c2, o2) = mkInt();
  final s = source();
  final k = 20;
  c.o.a = s;
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:31:6 ctrl_int');
  final (c, o) = mkInt();
  final (c2, o2) = mkInt();
  final s = source();
  final k = 20;
  c.o.a = s;
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:41:6 ctrl2_int');
  final (c, o) = mkInt();
  final (c2, o2) = mkInt();
  final s = source();
  final k = 20;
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

(CString, ObjString) mkString() {
  p('fixture.dart:61:22 mkString');
  final o = ObjString('c30');
  return (CString(o), o);
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  final (c, o) = mkString();
  final (c2, o2) = mkString();
  final s = sourceString();
  final k = 'c20';
  c.o.a = s;
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:77:6 ctrl_string');
  final (c, o) = mkString();
  final (c2, o2) = mkString();
  final s = sourceString();
  final k = 'c20';
  c.o.a = s;
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:87:6 ctrl2_string');
  final (c, o) = mkString();
  final (c2, o2) = mkString();
  final s = sourceString();
  final k = 'c20';
  c.o.a = k;
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
