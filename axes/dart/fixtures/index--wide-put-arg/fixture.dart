import 'package:rivus_bench_rt/rt.dart';

// index--wide-put-arg: for each type a flow function and two controls, each of which differs from it in one line.

class ItInt {
  final int v;
  final int w;
  ItInt(this.v, this.w);
}

dynamic makeInt(int x, int y) => ItInt(x, y); // @p 33-44 fixture.dart:11:9 makeInt

void putInt(Map<String, dynamic> o, dynamic e) {
  p('fixture.dart:13:6 putInt');
  o['a'] = e;
}

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  putInt(m, makeInt(s, k));
  sink(m['a']!.v);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  putInt(m, makeInt(s, k));
  sink(m['a']!.w);
}

void ctrl2_int() {
  p('fixture.dart:38:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = <String, ItInt>{};
  final m2 = <String, ItInt>{'a': ItInt(k, k)};
  putInt(m, makeInt(s, k));
  sink(m2['a']!.v);
}

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
}

dynamic makeString(String x, String y) => ItString(x, y); // @p 42-56 fixture.dart:54:9 makeString

void putString(Map<String, dynamic> o, dynamic e) {
  p('fixture.dart:56:6 putString');
  o['a'] = e;
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  putString(m, makeString(s, k));
  sinkString(m['a']!.v);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  putString(m, makeString(s, k));
  sinkString(m['a']!.w);
}

void ctrl2_string() {
  p('fixture.dart:81:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = <String, ItString>{};
  final m2 = <String, ItString>{'a': ItString(k, k)};
  putString(m, makeString(s, k));
  sinkString(m2['a']!.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
