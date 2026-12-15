import 'package:rivus_bench_rt/rt.dart';

// depth--elfld-5: for each type a flow function and its control, which differs from it in one line.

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

class Lv4Int {
  final x = Lv3Int();
}

class Lv5Int {
  final x = Lv4Int();
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final xs = [Lv5Int(), Lv5Int()];
  xs[0].x.x.x.x.a = source();
  sink(xs[0].x.x.x.x.a);
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  final xs = [Lv5Int(), Lv5Int()];
  xs[0].x.x.x.x.a = source();
  sink(xs[0].x.x.x.x.b);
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

class Lv4String {
  final x = Lv3String();
}

class Lv5String {
  final x = Lv4String();
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final xs = [Lv5String(), Lv5String()];
  xs[0].x.x.x.x.a = sourceString();
  sinkString(xs[0].x.x.x.x.a);
}

void ctrl_string() {
  p('fixture.dart:68:6 ctrl_string');
  final xs = [Lv5String(), Lv5String()];
  xs[0].x.x.x.x.a = sourceString();
  sinkString(xs[0].x.x.x.x.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
