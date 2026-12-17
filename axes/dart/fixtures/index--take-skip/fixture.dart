import 'package:rivus_bench_rt/rt.dart';

// index--take-skip: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(30, 20), ItmInt(source(), 20)];
  sink(xs.skip(1).first.a);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(source(), 20)];
  sink(xs.skip(0).first.a);
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final xs = [ItmString('c30', 'c20'), ItmString(sourceString(), 'c20')];
  sinkString(xs.skip(1).first.a);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString(sourceString(), 'c20')];
  sinkString(xs.skip(0).first.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
