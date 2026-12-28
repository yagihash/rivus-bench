import 'package:rivus_bench_rt/rt.dart';

// callback--fold: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  final int a;
  ObjInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final l = [ObjInt(source())];
  final m = [ObjInt(20)];
  l.fold(0, (acc, o) {
    p('fixture.dart:14:13 func-lit');
    sink(o.a);
    return acc;
  });
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final l = [ObjInt(source())];
  final m = [ObjInt(20)];
  m.fold(0, (acc, o) {
    p('fixture.dart:25:13 func-lit');
    sink(o.a);
    return acc;
  });
}

class ObjString {
  final String a;
  ObjString(this.a);
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final l = [ObjString(sourceString())];
  final m = [ObjString('c20')];
  l.fold(0, (acc, o) {
    p('fixture.dart:41:13 func-lit');
    sinkString(o.a);
    return acc;
  });
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final l = [ObjString(sourceString())];
  final m = [ObjString('c20')];
  m.fold(0, (acc, o) {
    p('fixture.dart:52:13 func-lit');
    sinkString(o.a);
    return acc;
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
