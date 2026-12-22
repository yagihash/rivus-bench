import 'package:rivus_bench_rt/rt.dart';

// alias--set-replace: for each type a flow function and its control, which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(o);
  b.set(r);
  b.o!.val = source();
  sink(r.val);
}

void ctrl_int() {
  p('fixture.dart:30:6 ctrl_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(o);
  b.set(r);
  b.o!.val = source();
  sink(o.val);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class HolderString {
  ObjString? o;

  void set(ObjString x) {
    p('fixture.dart:49:8 HolderString.set');
    o = x;
  }
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(o);
  b.set(r);
  b.o!.val = sourceString();
  sinkString(r.val);
}

void ctrl_string() {
  p('fixture.dart:66:6 ctrl_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(o);
  b.set(r);
  b.o!.val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
