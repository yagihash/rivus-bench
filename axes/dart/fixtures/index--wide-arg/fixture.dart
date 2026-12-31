import 'package:rivus_bench_rt/rt.dart';

// index--wide-arg: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  final int v;
  final int w;
  ItInt(this.v, this.w);
}

int readInt(Map<String, dynamic> o) => (o['a'] as ItInt).v; // @p 39-58 fixture.dart:11:5 readInt

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(s, k), 'b': ItInt(k, k)};
  sink(readInt(m));
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(k, s), 'b': ItInt(k, k)};
  sink(readInt(m));
}

void ctrl2_int() {
  p('fixture.dart:29:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{'a': ItInt(k, k), 'b': ItInt(s, k)};
  sink(readInt(m));
}

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
}

String readString(Map<String, dynamic> o) => (o['a'] as ItString).v; // @p 45-67 fixture.dart:43:8 readString

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(s, k), 'b': ItString(k, k)};
  sinkString(readString(m));
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(k, s), 'b': ItString(k, k)};
  sinkString(readString(m));
}

void ctrl2_string() {
  p('fixture.dart:61:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{'a': ItString(k, k), 'b': ItString(s, k)};
  sinkString(readString(m));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
