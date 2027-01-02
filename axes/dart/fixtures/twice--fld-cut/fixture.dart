import 'package:rivus_bench_rt/rt.dart';

// twice--fld-cut: for each type a flow function and two controls, each of which differs from it in one line.

class OString {
  String a = '';
}

OString fString(String x) {
  p('fixture.dart:9:9 fString');
  final b = OString();
  b.a = 'p' + x;
  b.a = x.substring(1);
  return b;
}

OString gString(String x) {
  p('fixture.dart:17:9 gString');
  final b = OString();
  b.a = 'p' + x;
  b.a = 'c30';
  return b;
}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final b = fString(s);
  sinkString(b.a);
}

void ctrl_string() {
  p('fixture.dart:33:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final b = gString(s);
  sinkString(b.a);
}

void ctrl2_string() {
  p('fixture.dart:41:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final b = fString(k);
  sinkString(b.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
