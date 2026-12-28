import 'package:rivus_bench_rt/rt.dart';

// callback--mapval: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  final int a;
  ObjInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final m = {20: ObjInt(source())};
  m.forEach((k, o) {
    p('fixture.dart:13:13 func-lit');
    sink(o.a);
  });
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final m = {source(): ObjInt(20)};
  m.forEach((k, o) {
    p('fixture.dart:22:13 func-lit');
    sink(o.a);
  });
}

class ObjString {
  final String a;
  ObjString(this.a);
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final m = {'c20': ObjString(sourceString())};
  m.forEach((k, o) {
    p('fixture.dart:36:13 func-lit');
    sinkString(o.a);
  });
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final m = {sourceString(): ObjString('c20')};
  m.forEach((k, o) {
    p('fixture.dart:45:13 func-lit');
    sinkString(o.a);
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
