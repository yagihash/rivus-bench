import 'package:rivus_bench_rt/rt.dart';

// callback--slice-pred: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  final int a;
  ObjInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final l = [ObjInt(source())];
  final m = [ObjInt(20)];
  l.any((o) {
    p('fixture.dart:14:9 func-lit');
    sink(o.a);
    return false;
  });
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final l = [ObjInt(source())];
  final m = [ObjInt(20)];
  m.any((o) {
    p('fixture.dart:25:9 func-lit');
    sink(o.a);
    return false;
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
  l.any((o) {
    p('fixture.dart:41:9 func-lit');
    sinkString(o.a);
    return false;
  });
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final l = [ObjString(sourceString())];
  final m = [ObjString('c20')];
  m.any((o) {
    p('fixture.dart:52:9 func-lit');
    sinkString(o.a);
    return false;
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
