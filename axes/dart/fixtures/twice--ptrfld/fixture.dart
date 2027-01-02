import 'package:rivus_bench_rt/rt.dart';

// twice--ptrfld: for each type a flow function and two controls, each of which differs from it in one line.

class OString {
  String a = '';
}

class HString {
  final OString o = OString();
}

void fString(HString h, String x) {
  p('fixture.dart:13:6 fString');
  h.o.a = 'p' + x;
  h.o.a = x;
}

void gString(HString h, String x) {
  p('fixture.dart:19:6 gString');
  h.o.a = 'p' + x;
  h.o.a = 'c30';
}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final h = HString();
  fString(h, s);
  sinkString(h.o.a);
}

void ctrl_string() {
  p('fixture.dart:34:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final h = HString();
  gString(h, s);
  sinkString(h.o.a);
}

void ctrl2_string() {
  p('fixture.dart:43:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final h = HString();
  fString(h, k);
  sinkString(h.o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
