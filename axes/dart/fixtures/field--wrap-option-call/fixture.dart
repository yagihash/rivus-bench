import 'package:rivus_bench_rt/rt.dart';

// field--wrap-option-call: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

ItmInt? getInt(List<ItmInt> xs, int i) {
  p('fixture.dart:11:9 getInt');
  if (i < xs.length) {
    return xs[i];
  }
  return null;
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final xs = [ItmInt(source(), 20)];
  final o = getInt(xs, 0);
  if (o != null) {
    sink(o.a);
  }
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final xs = [ItmInt(source(), 20)];
  final o = getInt(xs, 0);
  if (o != null) {
    sink(o.b);
  }
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

ItmString? getString(List<ItmString> xs, int i) {
  p('fixture.dart:43:12 getString');
  if (i < xs.length) {
    return xs[i];
  }
  return null;
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final o = getString(xs, 0);
  if (o != null) {
    sinkString(o.a);
  }
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final o = getString(xs, 0);
  if (o != null) {
    sinkString(o.b);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
