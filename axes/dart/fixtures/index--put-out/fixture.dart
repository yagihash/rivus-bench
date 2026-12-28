import 'package:rivus_bench_rt/rt.dart';

// index--put-out: for each type a flow function and its control, which differs from it in one line.

void putInt(Map<String, int> m, int v) {
  p('fixture.dart:5:6 putInt');
  m['a'] = v;
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final m = <String, int>{};
  final n = <String, int>{};
  putInt(m, source());
  putInt(n, 20);
  sink(m['a']!);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final m = <String, int>{};
  final n = <String, int>{};
  putInt(m, source());
  putInt(n, 20);
  sink(n['a']!);
}

void putString(Map<String, String> m, String v) {
  p('fixture.dart:28:6 putString');
  m['a'] = v;
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final m = <String, String>{};
  final n = <String, String>{};
  putString(m, sourceString());
  putString(n, 'c20');
  sinkString(m['a']!);
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final m = <String, String>{};
  final n = <String, String>{};
  putString(m, sourceString());
  putString(n, 'c20');
  sinkString(n['a']!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
