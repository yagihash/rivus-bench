import 'package:rivus_bench_rt/rt.dart';

// combo--elem-alias-late: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  xs[0].a = source();
  final r = xs[0];
  sink(r.a);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  xs[0].a = source();
  final r = xs[1];
  sink(r.a);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  xs[0].a = sourceString();
  final r = xs[0];
  sinkString(r.a);
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  xs[0].a = sourceString();
  final r = xs[1];
  sinkString(r.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
