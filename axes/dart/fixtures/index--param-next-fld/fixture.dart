import 'package:rivus_bench_rt/rt.dart';

// index--param-next-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

int nextInt(List<ItmInt> es) {
  p('fixture.dart:11:5 nextInt');
  final it = es.iterator;
  if (it.moveNext()) {
    return it.current.a;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  sink(nextInt([ItmInt(source(), 20)]));
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  sink(nextInt([ItmInt(20, source())]));
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

String nextString(List<ItmString> es) {
  p('fixture.dart:36:8 nextString');
  final it = es.iterator;
  if (it.moveNext()) {
    return it.current.a;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  sinkString(nextString([ItmString(sourceString(), 'c20')]));
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  sinkString(nextString([ItmString('c20', sourceString())]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
