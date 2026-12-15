import 'package:rivus_bench_rt/rt.dart';

// depth--fld-2: for each type a flow function and its control, which differs from it in one line.

class Lv1Int {
  int a = 20;
  int b = 30;
}

class Lv2Int {
  final x = Lv1Int();
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final o = Lv2Int();
  o.x.a = source();
  sink(o.x.a);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final o = Lv2Int();
  o.x.a = source();
  sink(o.x.b);
}

class Lv1String {
  String a = 'c20';
  String b = 'c30';
}

class Lv2String {
  final x = Lv1String();
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final o = Lv2String();
  o.x.a = sourceString();
  sinkString(o.x.a);
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final o = Lv2String();
  o.x.a = sourceString();
  sinkString(o.x.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
