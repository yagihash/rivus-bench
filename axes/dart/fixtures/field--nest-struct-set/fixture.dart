import 'package:rivus_bench_rt/rt.dart';

// field--nest-struct-set: for each type a flow function and its control, which differs from it in one line.

class NInInt {
  int b = 20;
}

class NOutInt {
  int a = 30;
  final inner = NInInt();
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final xs = [NOutInt()];
  xs[0].inner.b = source();
  xs[0].a = 20;
  sink(xs[0].inner.b);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final xs = [NOutInt()];
  xs[0].inner.b = source();
  xs[0].a = 20;
  sink(xs[0].a);
}

class NInString {
  String b = 'c20';
}

class NOutString {
  String a = 'c30';
  final inner = NInString();
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final xs = [NOutString()];
  xs[0].inner.b = sourceString();
  xs[0].a = 'c20';
  sinkString(xs[0].inner.b);
}

void ctrl_string() {
  p('fixture.dart:47:6 ctrl_string');
  final xs = [NOutString()];
  xs[0].inner.b = sourceString();
  xs[0].a = 'c20';
  sinkString(xs[0].a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
