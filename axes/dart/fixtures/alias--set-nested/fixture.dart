import 'package:rivus_bench_rt/rt.dart';

// alias--set-nested: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  ObjInt(this.val);
}

class InnerInt {
  ObjInt? o;
}

class HolderInt {
  final inner = InnerInt();

  void set(ObjInt x) {
    p('fixture.dart:17:8 HolderInt.set');
    inner.o = x;
  }
}

void flow_int() {
  p('fixture.dart:23:6 flow_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(o);
  b.inner.o!.val = source();
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  final o = ObjInt(20);
  final r = ObjInt(30);
  final b = HolderInt();
  b.set(r);
  b.inner.o!.val = source();
  sink(o.val);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class InnerString {
  ObjString? o;
}

class HolderString {
  final inner = InnerString();

  void set(ObjString x) {
    p('fixture.dart:55:8 HolderString.set');
    inner.o = x;
  }
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(o);
  b.inner.o!.val = sourceString();
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final o = ObjString('c20');
  final r = ObjString('c30');
  final b = HolderString();
  b.set(r);
  b.inner.o!.val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
