import 'package:rivus_bench_rt/rt.dart';

// depth--elfld-3: for each type a flow function and its control, which differs from it in one line.

class Lv1Int {
  int a = 20;
  int b = 30;
}

class Lv2Int {
  final x = Lv1Int();
}

class Lv3Int {
  final x = Lv2Int();
}

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final xs = [Lv3Int(), Lv3Int()];
  xs[0].x.x.a = source();
  sink(xs[0].x.x.a);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final xs = [Lv3Int(), Lv3Int()];
  xs[0].x.x.a = source();
  sink(xs[0].x.x.b);
}

class Lv1String {
  String a = 'c20';
  String b = 'c30';
}

class Lv2String {
  final x = Lv1String();
}

class Lv3String {
  final x = Lv2String();
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final xs = [Lv3String(), Lv3String()];
  xs[0].x.x.a = sourceString();
  sinkString(xs[0].x.x.a);
}

void ctrl_string() {
  p('fixture.dart:52:6 ctrl_string');
  final xs = [Lv3String(), Lv3String()];
  xs[0].x.x.a = sourceString();
  sinkString(xs[0].x.x.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
