import 'package:rivus_bench_rt/rt.dart';

// callback--sort: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  final int a;
  ObjInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final es = [ObjInt(source()), ObjInt(20)];
  es.sort((x, y) {
    p('fixture.dart:13:11 func-lit');
    sink(x.a);
    return 0;
  });
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final es = [ObjInt(20), ObjInt(source())];
  es.sort((x, y) {
    p('fixture.dart:23:11 func-lit');
    sink(x.a);
    return 0;
  });
}

class ObjString {
  final String a;
  ObjString(this.a);
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final es = [ObjString(sourceString()), ObjString('c20')];
  es.sort((x, y) {
    p('fixture.dart:38:11 func-lit');
    sinkString(x.a);
    return 0;
  });
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final es = [ObjString('c20'), ObjString(sourceString())];
  es.sort((x, y) {
    p('fixture.dart:48:11 func-lit');
    sinkString(x.a);
    return 0;
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
