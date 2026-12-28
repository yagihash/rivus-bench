import 'package:rivus_bench_rt/rt.dart';

// index--param-max-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int k;
  ItmInt(this.a, this.k);
}

int maxFldInt(List<ItmInt> es) {
  p('fixture.dart:11:5 maxFldInt');
  final e = es.reduce((x, y) {
    p('fixture.dart:13:23 func-lit');
    return x.k >= y.k ? x : y;
  });
  return e.a;
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  sink(maxFldInt([ItmInt(20, 1), ItmInt(source(), 3), ItmInt(20, 2)]));
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  sink(maxFldInt([ItmInt(source(), 1), ItmInt(20, 3), ItmInt(20, 2)]));
}

class ItmString {
  final String a;
  final int k;
  ItmString(this.a, this.k);
}

String maxFldString(List<ItmString> es) {
  p('fixture.dart:36:8 maxFldString');
  final e = es.reduce((x, y) {
    p('fixture.dart:38:23 func-lit');
    return x.k >= y.k ? x : y;
  });
  return e.a;
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  sinkString(maxFldString([ItmString('c20', 1), ItmString(sourceString(), 3), ItmString('c20', 2)]));
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  sinkString(maxFldString([ItmString(sourceString(), 1), ItmString('c20', 3), ItmString('c20', 2)]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
