import 'package:rivus_bench_rt/rt.dart';

// origin--hold-map: for each type a flow function and two controls, each of which differs from it in one line.

class CInt {
  Map<String, int> m;
  CInt(this.m);
}

CInt mkInt(Map<String, int> m) {
  p('fixture.dart:10:6 mkInt');
  return CInt(m);
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final m = <String, int>{'a': 30};
  final m2 = <String, int>{'a': 30};
  final s = source();
  final k = 20;
  final c = mkInt(m);
  c.m['a'] = s;
  sink(m['a']!);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final m = <String, int>{'a': 30};
  final m2 = <String, int>{'a': 30};
  final s = source();
  final k = 20;
  final c = mkInt(m);
  c.m['a'] = s;
  sink(m2['a']!);
}

void ctrl2_int() {
  p('fixture.dart:37:6 ctrl2_int');
  final m = <String, int>{'a': 30};
  final m2 = <String, int>{'a': 30};
  final s = source();
  final k = 20;
  final c = mkInt(m);
  c.m['a'] = k;
  sink(m['a']!);
}

class CString {
  Map<String, String> m;
  CString(this.m);
}

CString mkString(Map<String, String> m) {
  p('fixture.dart:53:9 mkString');
  return CString(m);
}

void flow_string() {
  p('fixture.dart:58:6 flow_string');
  final m = <String, String>{'a': 'c30'};
  final m2 = <String, String>{'a': 'c30'};
  final s = sourceString();
  final k = 'c20';
  final c = mkString(m);
  c.m['a'] = s;
  sinkString(m['a']!);
}

void ctrl_string() {
  p('fixture.dart:69:6 ctrl_string');
  final m = <String, String>{'a': 'c30'};
  final m2 = <String, String>{'a': 'c30'};
  final s = sourceString();
  final k = 'c20';
  final c = mkString(m);
  c.m['a'] = s;
  sinkString(m2['a']!);
}

void ctrl2_string() {
  p('fixture.dart:80:6 ctrl2_string');
  final m = <String, String>{'a': 'c30'};
  final m2 = <String, String>{'a': 'c30'};
  final s = sourceString();
  final k = 'c20';
  final c = mkString(m);
  c.m['a'] = k;
  sinkString(m['a']!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
