import 'package:rivus_bench_rt/rt.dart';

// index--wide-put: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  final int v;
  final int w;
  ItInt(this.v, this.w);
}

dynamic makeInt(int x, int y) => ItInt(x, y); // @p 33-44 fixture.dart:11:9 makeInt

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeInt(s, k);
  sink(m['a']!.v);
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeInt(s, k);
  sink(m['a']!.w);
}

void ctrl2_int() {
  p('fixture.dart:35:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeInt(s, k);
  sink(m2['a']!.v);
}

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
}

dynamic makeString(String x, String y) => ItString(x, y); // @p 42-56 fixture.dart:52:9 makeString

void flow_string() {
  p('fixture.dart:54:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeString(s, k);
  sinkString(m['a']!.v);
}

void ctrl_string() {
  p('fixture.dart:65:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeString(s, k);
  sinkString(m['a']!.w);
}

void ctrl2_string() {
  p('fixture.dart:76:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  final Map<String, dynamic> o = m;
  o['a'] = makeString(s, k);
  sinkString(m2['a']!.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
