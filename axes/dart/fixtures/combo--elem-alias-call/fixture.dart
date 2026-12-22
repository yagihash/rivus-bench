import 'package:rivus_bench_rt/rt.dart';

// combo--elem-alias-call: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

ItmInt atInt(List<ItmInt> xs, int i) {
  p('fixture.dart:11:8 atInt');
  return xs[i];
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  final r = atInt(xs, 0);
  xs[0].a = source();
  sink(r.a);
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  final r = atInt(xs, 1);
  xs[0].a = source();
  sink(r.a);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

ItmString atString(List<ItmString> xs, int i) {
  p('fixture.dart:38:11 atString');
  return xs[i];
}

void flow_string() {
  p('fixture.dart:43:6 flow_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  final r = atString(xs, 0);
  xs[0].a = sourceString();
  sinkString(r.a);
}

void ctrl_string() {
  p('fixture.dart:51:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  final r = atString(xs, 1);
  xs[0].a = sourceString();
  sinkString(r.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
