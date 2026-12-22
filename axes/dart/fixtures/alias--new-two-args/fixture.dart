import 'package:rivus_bench_rt/rt.dart';

// alias--new-two-args: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class HolderInt {
  ObjInt? o;
}

void linkInt(HolderInt a, HolderInt b) {
  p('fixture.dart:15:6 linkInt');
  final o = ObjInt(20);
  a.o = o;
  b.o = o;
}

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final a = HolderInt();
  final b = HolderInt();
  final c = HolderInt();
  final e = HolderInt();
  linkInt(a, b);
  linkInt(c, e);
  a.o!.val = source();
  sink(b.o!.val);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final a = HolderInt();
  final b = HolderInt();
  final c = HolderInt();
  final e = HolderInt();
  linkInt(a, b);
  linkInt(c, e);
  a.o!.val = source();
  sink(e.o!.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  ObjString? o;
}

void linkString(HolderString a, HolderString b) {
  p('fixture.dart:56:6 linkString');
  final o = ObjString('c20');
  a.o = o;
  b.o = o;
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final a = HolderString();
  final b = HolderString();
  final c = HolderString();
  final e = HolderString();
  linkString(a, b);
  linkString(c, e);
  a.o!.val = sourceString();
  sinkString(b.o!.val);
}

void ctrl_string() {
  p('fixture.dart:75:6 ctrl_string');
  final a = HolderString();
  final b = HolderString();
  final c = HolderString();
  final e = HolderString();
  linkString(a, b);
  linkString(c, e);
  a.o!.val = sourceString();
  sinkString(e.o!.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
