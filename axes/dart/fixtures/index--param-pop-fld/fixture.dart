import 'package:rivus_bench_rt/rt.dart';

// index--param-pop-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  ItmInt(this.a);
}

int popFldInt(List<ItmInt> es) {
  p('fixture.dart:10:5 popFldInt');
  return es.removeLast().a;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  sink(popFldInt([ItmInt(20), ItmInt(source())]));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  sink(popFldInt([ItmInt(source()), ItmInt(20)]));
}

class ItmString {
  final String a;
  ItmString(this.a);
}

String popFldString(List<ItmString> es) {
  p('fixture.dart:30:8 popFldString');
  return es.removeLast().a;
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  sinkString(popFldString([ItmString('c20'), ItmString(sourceString())]));
}

void ctrl_string() {
  p('fixture.dart:40:6 ctrl_string');
  sinkString(popFldString([ItmString(sourceString()), ItmString('c20')]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
