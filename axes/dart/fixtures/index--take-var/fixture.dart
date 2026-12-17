import 'package:rivus_bench_rt/rt.dart';

// index--take-var: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(source(), 20), ItmInt(30, 20)];
  final i = xs.length - 2;
  sink(xs[i].a);
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final xs = [ItmInt(source(), 20), ItmInt(30, 20)];
  final i = xs.length - 1;
  sink(xs[i].a);
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  final xs = [ItmString(sourceString(), 'c20'), ItmString('c30', 'c20')];
  final i = xs.length - 2;
  sinkString(xs[i].a);
}

void ctrl_string() {
  p('fixture.dart:38:6 ctrl_string');
  final xs = [ItmString(sourceString(), 'c20'), ItmString('c30', 'c20')];
  final i = xs.length - 1;
  sinkString(xs[i].a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
