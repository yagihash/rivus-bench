import 'package:rivus_bench_rt/rt.dart';

// index--write-method: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  int a;
  int b;
  ItmInt(this.a, this.b);

  void set(int v) {
    p('fixture.dart:10:8 ItmInt.set');
    a = v;
  }
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  xs[0].set(source());
  sink(xs[0].a);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(30, 20)];
  xs[0].set(source());
  sink(xs[1].a);
}

class ItmString {
  String a;
  String b;
  ItmString(this.a, this.b);

  void set(String v) {
    p('fixture.dart:35:8 ItmString.set');
    a = v;
  }
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  xs[0].set(sourceString());
  sinkString(xs[0].a);
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString('c30', 'c20')];
  xs[0].set(sourceString());
  sinkString(xs[1].a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
