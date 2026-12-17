import 'package:rivus_bench_rt/rt.dart';

// field--nest-list-lit: for each type a flow function and its control, which differs from it in one line.

class HoldInt {
  final int a;
  final List<int> vs;
  HoldInt(this.a, this.vs);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [HoldInt(20, [source(), 30])];
  sink(xs[0].vs[0]);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final xs = [HoldInt(20, [source(), 30])];
  sink(xs[0].a);
}

class HoldString {
  final String a;
  final List<String> vs;
  HoldString(this.a, this.vs);
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final xs = [HoldString('c20', [sourceString(), 'c30'])];
  sinkString(xs[0].vs[0]);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final xs = [HoldString('c20', [sourceString(), 'c30'])];
  sinkString(xs[0].a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
