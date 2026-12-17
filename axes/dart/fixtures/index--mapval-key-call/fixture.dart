import 'package:rivus_bench_rt/rt.dart';

// index--mapval-key-call: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

int pickInt(Map<String, ItmInt> m, String k) {
  p('fixture.dart:11:5 pickInt');
  return m[k]!.a;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final m = {'j': ItmInt(source(), 20), 'k': ItmInt(30, 20)};
  sink(pickInt(m, 'j'));
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final m = {'j': ItmInt(source(), 20), 'k': ItmInt(30, 20)};
  sink(pickInt(m, 'k'));
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

String pickString(Map<String, ItmString> m, String k) {
  p('fixture.dart:34:8 pickString');
  return m[k]!.a;
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final m = {'j': ItmString(sourceString(), 'c20'), 'k': ItmString('c30', 'c20')};
  sinkString(pickString(m, 'j'));
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final m = {'j': ItmString(sourceString(), 'c20'), 'k': ItmString('c30', 'c20')};
  sinkString(pickString(m, 'k'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
