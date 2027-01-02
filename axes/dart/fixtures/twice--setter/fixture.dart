import 'package:rivus_bench_rt/rt.dart';

// twice--setter: for each type a flow function and two controls, each of which differs from it in one line.

class OString {
  String a = '';

  void set(String v) {
    p('fixture.dart:8:8 OString.set');
    a = v;
  }
}

void fString(OString b, String x) {
  p('fixture.dart:14:6 fString');
  b.set('p' + x);
  b.set(x);
}

void gString(OString b, String x) {
  p('fixture.dart:20:6 gString');
  b.set('p' + x);
  b.set('c30');
}

void flow_string() {
  p('fixture.dart:26:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final b = OString();
  fString(b, s);
  sinkString(b.a);
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final b = OString();
  gString(b, s);
  sinkString(b.a);
}

void ctrl2_string() {
  p('fixture.dart:44:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final b = OString();
  fString(b, k);
  sinkString(b.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
