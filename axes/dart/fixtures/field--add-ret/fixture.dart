import 'package:rivus_bench_rt/rt.dart';

// field--add-ret: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

List<ItmInt> addInt(List<ItmInt> es, ItmInt e) {
  p('fixture.dart:11:14 addInt');
  return [...es, e];
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final es = addInt(<ItmInt>[], ItmInt(source(), 20));
  sink(es[0].a);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final es = addInt(<ItmInt>[], ItmInt(source(), 20));
  sink(es[0].b);
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

List<ItmString> addString(List<ItmString> es, ItmString e) {
  p('fixture.dart:34:17 addString');
  return [...es, e];
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final es = addString(<ItmString>[], ItmString(sourceString(), 'c20'));
  sinkString(es[0].a);
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final es = addString(<ItmString>[], ItmString(sourceString(), 'c20'));
  sinkString(es[0].b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
