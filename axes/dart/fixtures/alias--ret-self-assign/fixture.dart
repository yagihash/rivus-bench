import 'package:rivus_bench_rt/rt.dart';

// alias--ret-self-assign: for each type a flow function and its control, which differs from it in one line.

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
  var o = ObjInt(30);
  o = o.w(20).w(source());
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  var o = ObjInt(30);
  o = o.w(source()).w(20);
  sink(o.a);
}

class ObjString {
  String a;

  ObjString(this.a);

  ObjString w(String v) {
    p('fixture.dart:36:13 ObjString.w');
    a = v;
    return this;
  }
}

void flow_string() {
  p('fixture.dart:43:6 flow_string');
  var o = ObjString('c30');
  o = o.w('c20').w(sourceString());
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  var o = ObjString('c30');
  o = o.w(sourceString()).w('c20');
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
