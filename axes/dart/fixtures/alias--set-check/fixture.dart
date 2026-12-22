import 'package:rivus_bench_rt/rt.dart';

// alias--set-check: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  ObjInt(this.val);
}

class HolderInt {
  ObjInt? o;

  void set(ObjInt x) {
    p('fixture.dart:13:8 HolderInt.set');
    o = x;
  }
}

void checkInt(ObjInt o) {
  p('fixture.dart:19:6 checkInt');
  sink(o.val);
}

void flow_int() {
  p('fixture.dart:24:6 flow_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(o);
  b.o!.val = source();
  checkInt(o);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(r);
  b.o!.val = source();
  checkInt(o);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class HolderString {
  ObjString? o;

  void set(ObjString x) {
    p('fixture.dart:52:8 HolderString.set');
    o = x;
  }
}

void checkString(ObjString o) {
  p('fixture.dart:58:6 checkString');
  sinkString(o.val);
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(o);
  b.o!.val = sourceString();
  checkString(o);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(r);
  b.o!.val = sourceString();
  checkString(o);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
