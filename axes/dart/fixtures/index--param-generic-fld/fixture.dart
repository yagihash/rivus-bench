import 'package:rivus_bench_rt/rt.dart';

// index--param-generic-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  ItmInt(this.a);
}

E firstGenInt<E>(List<E> es) {
  p('fixture.dart:10:3 firstGenInt');
  return es[0];
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  sink(firstGenInt([ItmInt(source()), ItmInt(20)]).a);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  sink(firstGenInt([ItmInt(20), ItmInt(source())]).a);
}

class ItmString {
  final String a;
  ItmString(this.a);
}

E firstGenString<E>(List<E> es) {
  p('fixture.dart:30:3 firstGenString');
  return es[0];
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  sinkString(firstGenString([ItmString(sourceString()), ItmString('c20')]).a);
}

void ctrl_string() {
  p('fixture.dart:40:6 ctrl_string');
  sinkString(firstGenString([ItmString('c20'), ItmString(sourceString())]).a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
