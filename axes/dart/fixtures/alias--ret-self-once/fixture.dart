import 'package:rivus_bench_rt/rt.dart';

// alias--ret-self-once: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int a;

  ObjInt(this.a);

  ObjInt w(int v) {
    p('fixture.dart:10:10 ObjInt.w');
    a = v;
    return this;
  }
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final o = ObjInt(20);
  final q = ObjInt(30);
  o.w(source());
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final o = ObjInt(20);
  final q = ObjInt(30);
  q.w(source());
  sink(o.a);
}

class ObjString {
  String a;

  ObjString(this.a);

  ObjString w(String v) {
    p('fixture.dart:38:13 ObjString.w');
    a = v;
    return this;
  }
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final o = ObjString('c20');
  final q = ObjString('c30');
  o.w(sourceString());
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  final o = ObjString('c20');
  final q = ObjString('c30');
  q.w(sourceString());
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
