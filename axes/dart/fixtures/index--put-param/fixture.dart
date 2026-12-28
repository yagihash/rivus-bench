import 'package:rivus_bench_rt/rt.dart';

// index--put-param: for each type a flow function and its control, which differs from it in one line.

int viaInt(int v, int w) {
  p('fixture.dart:5:5 viaInt');
  final m = <String, int>{};
  m['a'] = v;
  m['b'] = w;
  return m['a']!;
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  sink(viaInt(source(), 20));
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  sink(viaInt(20, source()));
}

String viaString(String v, String w) {
  p('fixture.dart:23:8 viaString');
  final m = <String, String>{};
  m['a'] = v;
  m['b'] = w;
  return m['a']!;
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  sinkString(viaString(sourceString(), 'c20'));
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  sinkString(viaString('c20', sourceString()));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
