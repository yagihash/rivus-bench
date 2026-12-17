import 'package:rivus_bench_rt/rt.dart';

// field--nest-list-call: for each type a flow function and its control, which differs from it in one line.

class HoldInt {
  final int a;
  final List<int> vs;
  HoldInt(this.a, this.vs);
}

int rdInt(HoldInt h) {
  p('fixture.dart:11:5 rdInt');
  return h.vs[0];
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final xs = [HoldInt(20, [source(), 30])];
  sink(rdInt(xs[0]));
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final xs = [HoldInt(source(), [20, 30])];
  sink(rdInt(xs[0]));
}

class HoldString {
  final String a;
  final List<String> vs;
  HoldString(this.a, this.vs);
}

String rdString(HoldString h) {
  p('fixture.dart:34:8 rdString');
  return h.vs[0];
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final xs = [HoldString('c20', [sourceString(), 'c30'])];
  sinkString(rdString(xs[0]));
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final xs = [HoldString(sourceString(), ['c20', 'c30'])];
  sinkString(rdString(xs[0]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
