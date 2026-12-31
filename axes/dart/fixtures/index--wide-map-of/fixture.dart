import 'package:rivus_bench_rt/rt.dart';

// index--wide-map-of: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  final int v;
  final int w;
  ItInt(this.v, this.w);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(s, k), 'b': ItInt(k, k)};
  final Map<String, dynamic> o = Map<String, ItInt>.of(m);
  sink((o['a'] as ItInt).v);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(s, k), 'b': ItInt(k, k)};
  final Map<String, dynamic> o = Map<String, ItInt>.of(m);
  sink((o['a'] as ItInt).w);
}

void ctrl2_int() {
  p('fixture.dart:29:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(s, k), 'b': ItInt(k, k)};
  final Map<String, dynamic> o = Map<String, ItInt>.of(m);
  sink((o['b'] as ItInt).v);
}

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
}

void flow_string() {
  p('fixture.dart:44:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(s, k), 'b': ItString(k, k)};
  final Map<String, dynamic> o = Map<String, ItString>.of(m);
  sinkString((o['a'] as ItString).v);
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(s, k), 'b': ItString(k, k)};
  final Map<String, dynamic> o = Map<String, ItString>.of(m);
  sinkString((o['a'] as ItString).w);
}

void ctrl2_string() {
  p('fixture.dart:62:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(s, k), 'b': ItString(k, k)};
  final Map<String, dynamic> o = Map<String, ItString>.of(m);
  sinkString((o['b'] as ItString).v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
