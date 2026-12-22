import 'package:rivus_bench_rt/rt.dart';

// alias--set-setter: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  ObjInt(this.val);
}

class HolderInt {
  ObjInt? _o;

  set current(ObjInt x) {
    p('fixture.dart:13:7 HolderInt.current');
    _o = x;
  }

  void write(int v) {
    p('fixture.dart:18:8 HolderInt.write');
    _o!.val = v;
  }
}

void flow_int() {
  p('fixture.dart:24:6 flow_int');
  final o = ObjInt(20);
  final p = ObjInt(30);
  final b = HolderInt();
  b.current = o;
  b.write(source());
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final o = ObjInt(20);
  final p = ObjInt(30);
  final b = HolderInt();
  b.current = p;
  b.write(source());
  sink(o.val);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class HolderString {
  ObjString? _o;

  set current(ObjString x) {
    p('fixture.dart:52:7 HolderString.current');
    _o = x;
  }

  void write(String v) {
    p('fixture.dart:57:8 HolderString.write');
    _o!.val = v;
  }
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final o = ObjString('c20');
  final p = ObjString('c30');
  final b = HolderString();
  b.current = o;
  b.write(sourceString());
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  final o = ObjString('c20');
  final p = ObjString('c30');
  final b = HolderString();
  b.current = p;
  b.write(sourceString());
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
