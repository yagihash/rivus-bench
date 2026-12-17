import 'package:rivus_bench_rt/rt.dart';

// combo--elem-alias-two: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  final p = xs[0];
  final q = xs[0];
  p.a = source();
  sink(q.a);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  final p = xs[0];
  final q = xs[0];
  p.a = source();
  sink(q.b);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  final p = xs[0];
  final q = xs[0];
  p.a = sourceString();
  sinkString(q.a);
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  final p = xs[0];
  final q = xs[0];
  p.a = sourceString();
  sinkString(q.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
