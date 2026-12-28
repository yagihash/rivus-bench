import 'package:rivus_bench_rt/rt.dart';

// index--param-pattern-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  ItmInt(this.a);
}

int patFldInt(List<ItmInt> es) {
  p('fixture.dart:10:5 patFldInt');
  final [e, ...] = es;
  return e.a;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  sink(patFldInt([ItmInt(source()), ItmInt(20)]));
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  sink(patFldInt([ItmInt(20), ItmInt(source())]));
}

class ItmString {
  final String a;
  ItmString(this.a);
}

String patFldString(List<ItmString> es) {
  p('fixture.dart:31:8 patFldString');
  final [e, ...] = es;
  return e.a;
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  sinkString(patFldString([ItmString(sourceString()), ItmString('c20')]));
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  sinkString(patFldString([ItmString('c20'), ItmString(sourceString())]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
