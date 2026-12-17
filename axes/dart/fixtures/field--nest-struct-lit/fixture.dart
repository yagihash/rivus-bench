import 'package:rivus_bench_rt/rt.dart';

// field--nest-struct-lit: for each type a flow function and its control, which differs from it in one line.

class NInInt {
  final int b;
  NInInt(this.b);
}

class NOutInt {
  final int a;
  final NInInt inner;
  NOutInt(this.a, this.inner);
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final xs = [NOutInt(source(), NInInt(20))];
  sink(xs[0].a);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final xs = [NOutInt(source(), NInInt(20))];
  sink(xs[0].inner.b);
}

class NInString {
  final String b;
  NInString(this.b);
}

class NOutString {
  final String a;
  final NInString inner;
  NOutString(this.a, this.inner);
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final xs = [NOutString(sourceString(), NInString('c20'))];
  sinkString(xs[0].a);
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final xs = [NOutString(sourceString(), NInString('c20'))];
  sinkString(xs[0].inner.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
