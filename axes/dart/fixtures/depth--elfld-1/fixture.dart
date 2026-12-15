import 'package:rivus_bench_rt/rt.dart';

// depth--elfld-1: for each type a flow function and its control, which differs from it in one line.

class Lv1Int {
  int a = 20;
  int b = 30;
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final xs = [Lv1Int(), Lv1Int()];
  xs[0].a = source();
  sink(xs[0].a);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final xs = [Lv1Int(), Lv1Int()];
  xs[0].a = source();
  sink(xs[0].b);
}

class Lv1String {
  String a = 'c20';
  String b = 'c30';
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final xs = [Lv1String(), Lv1String()];
  xs[0].a = sourceString();
  sinkString(xs[0].a);
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  final xs = [Lv1String(), Lv1String()];
  xs[0].a = sourceString();
  sinkString(xs[0].b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
