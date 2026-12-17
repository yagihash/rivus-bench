import 'package:rivus_bench_rt/rt.dart';

// field--wrap-option: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(source(), 20)];
  final ItmInt? o = xs.isEmpty ? null : xs[0];
  if (o != null) {
    sink(o.a);
  }
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final xs = [ItmInt(source(), 20)];
  final ItmInt? o = xs.isEmpty ? null : xs[0];
  if (o != null) {
    sink(o.b);
  }
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final ItmString? o = xs.isEmpty ? null : xs[0];
  if (o != null) {
    sinkString(o.a);
  }
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final ItmString? o = xs.isEmpty ? null : xs[0];
  if (o != null) {
    sinkString(o.b);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
