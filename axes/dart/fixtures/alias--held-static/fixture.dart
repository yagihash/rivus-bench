import 'package:rivus_bench_rt/rt.dart';

// alias--held-static: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class RegInt {
  static ObjInt? one;
  static ObjInt? two;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  RegInt.one = a;
  RegInt.two = b;
  RegInt.one!.val = source();
  sink(a.val);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  RegInt.one = a;
  RegInt.two = b;
  RegInt.one!.val = source();
  sink(b.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class RegString {
  static ObjString? one;
  static ObjString? two;
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  RegString.one = a;
  RegString.two = b;
  RegString.one!.val = sourceString();
  sinkString(a.val);
}

void ctrl_string() {
  p('fixture.dart:57:6 ctrl_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  RegString.one = a;
  RegString.two = b;
  RegString.one!.val = sourceString();
  sinkString(b.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
