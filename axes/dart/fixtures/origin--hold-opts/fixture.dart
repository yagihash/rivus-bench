import 'package:rivus_bench_rt/rt.dart';

// origin--hold-opts: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class CInt {
  late ObjInt o;

  CInt(void Function(CInt) opt) {
    p('fixture.dart:13:3 CInt');
    opt(this);
  }
}

void Function(CInt) withInt(ObjInt o) {
  p('fixture.dart:19:21 withInt');
  return (c) {
    p('fixture.dart:21:10 func-lit');
    c.o = o;
  };
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  CInt(withInt(o)).o.a = s;
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:37:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  CInt(withInt(o)).o.a = s;
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:47:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  CInt(withInt(o)).o.a = k;
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class CString {
  late ObjString o;

  CString(void Function(CString) opt) {
    p('fixture.dart:65:3 CString');
    opt(this);
  }
}

void Function(CString) withString(ObjString o) {
  p('fixture.dart:71:24 withString');
  return (c) {
    p('fixture.dart:73:10 func-lit');
    c.o = o;
  };
}

void flow_string() {
  p('fixture.dart:79:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  CString(withString(o)).o.a = s;
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:89:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  CString(withString(o)).o.a = s;
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:99:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  CString(withString(o)).o.a = k;
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
