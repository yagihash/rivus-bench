import 'package:rivus_bench_rt/rt.dart';

// index--param-get-fld: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

int getInt(List<ItmInt> es) {
  p('fixture.dart:11:5 getInt');
  if (es.isNotEmpty) {
    return es.elementAt(0).a;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final es = <ItmInt>[];
  es.add(ItmInt(source(), 20));
  sink(getInt(es));
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final es = <ItmInt>[];
  es.add(ItmInt(20, source()));
  sink(getInt(es));
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

String getString(List<ItmString> es) {
  p('fixture.dart:39:8 getString');
  if (es.isNotEmpty) {
    return es.elementAt(0).a;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final es = <ItmString>[];
  es.add(ItmString(sourceString(), 'c20'));
  sinkString(getString(es));
}

void ctrl_string() {
  p('fixture.dart:54:6 ctrl_string');
  final es = <ItmString>[];
  es.add(ItmString('c20', sourceString()));
  sinkString(getString(es));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
