import 'package:rivus_bench_rt/rt.dart';

// index--param-for-fld-lit: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

int forFldInt(List<ItmInt> es) {
  p('fixture.dart:11:5 forFldInt');
  for (final e in es) {
    return e.a;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  sink(forFldInt([ItmInt(source(), 20)]));
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  sink(forFldInt([ItmInt(20, source())]));
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

String forFldString(List<ItmString> es) {
  p('fixture.dart:35:8 forFldString');
  for (final e in es) {
    return e.a;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:43:6 flow_string');
  sinkString(forFldString([ItmString(sourceString(), 'c20')]));
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  sinkString(forFldString([ItmString('c20', sourceString())]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
