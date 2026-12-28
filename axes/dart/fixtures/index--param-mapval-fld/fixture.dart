import 'package:rivus_bench_rt/rt.dart';

// index--param-mapval-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

int mapValInt(Map<String, ItmInt> m, Map<String, ItmInt> n) {
  p('fixture.dart:11:5 mapValInt');
  return m.values.first.a;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final m = {'x': ItmInt(source(), 20)};
  final n = {'y': ItmInt(30, 20)};
  sink(mapValInt(m, n));
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final m = {'x': ItmInt(20, source())};
  final n = {'y': ItmInt(30, 20)};
  sink(mapValInt(m, n));
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

String mapValString(Map<String, ItmString> m, Map<String, ItmString> n) {
  p('fixture.dart:36:8 mapValString');
  return m.values.first.a;
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final m = {'x': ItmString(sourceString(), 'c20')};
  final n = {'y': ItmString('c30', 'c20')};
  sinkString(mapValString(m, n));
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final m = {'x': ItmString('c20', sourceString())};
  final n = {'y': ItmString('c30', 'c20')};
  sinkString(mapValString(m, n));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
