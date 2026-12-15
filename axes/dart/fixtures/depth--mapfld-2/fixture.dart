import 'package:rivus_bench_rt/rt.dart';

// depth--mapfld-2: for each type a flow function and its control, which differs from it in one line.

class Lv1Int {
  int a = 20;
  int b = 30;
}

class Lv2Int {
  final x = Lv1Int();
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final m = {'k': Lv2Int()};
  m['k']!.x.a = source();
  sink(m['k']!.x.a);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final m = {'k': Lv2Int()};
  m['k']!.x.a = source();
  sink(m['k']!.x.b);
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
  final m = {'k': Lv2String()};
  m['k']!.x.a = sourceString();
  sinkString(m['k']!.x.a);
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final m = {'k': Lv2String()};
  m['k']!.x.a = sourceString();
  sinkString(m['k']!.x.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
