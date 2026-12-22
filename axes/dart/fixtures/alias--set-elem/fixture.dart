import 'package:rivus_bench_rt/rt.dart';

// alias--set-elem: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  ObjInt(this.val);
}

class HolderInt {
  final os = <ObjInt>[];

  void add(ObjInt x) {
    p('fixture.dart:13:8 HolderInt.add');
    os.add(x);
  }
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final o = ObjInt(20);
  final p = ObjInt(30);
  final b = HolderInt();
  b.add(o);
  b.os[0].val = source();
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final o = ObjInt(20);
  final p = ObjInt(30);
  final b = HolderInt();
  b.add(p);
  b.os[0].val = source();
  sink(o.val);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class HolderString {
  final os = <ObjString>[];

  void add(ObjString x) {
    p('fixture.dart:47:8 HolderString.add');
    os.add(x);
  }
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  final o = ObjString('c20');
  final p = ObjString('c30');
  final b = HolderString();
  b.add(o);
  b.os[0].val = sourceString();
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:63:6 ctrl_string');
  final o = ObjString('c20');
  final p = ObjString('c30');
  final b = HolderString();
  b.add(p);
  b.os[0].val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
