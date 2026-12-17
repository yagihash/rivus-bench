import 'package:rivus_bench_rt/rt.dart';

// field--wrap-option-unwrap: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(source(), 20)];
  final ItmInt? o = xs.isEmpty ? null : xs[0];
  final e = o!;
  sink(e.a);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final xs = [ItmInt(source(), 20)];
  final ItmInt? o = xs.isEmpty ? null : xs[0];
  final e = o!;
  sink(e.b);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final ItmString? o = xs.isEmpty ? null : xs[0];
  final e = o!;
  sinkString(e.a);
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  final xs = [ItmString(sourceString(), 'c20')];
  final ItmString? o = xs.isEmpty ? null : xs[0];
  final e = o!;
  sinkString(e.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
