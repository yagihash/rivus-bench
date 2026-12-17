import 'package:rivus_bench_rt/rt.dart';

// index--take-for: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final xs = [ItmInt(source(), 20), ItmInt(30, 20)];
  for (final e in xs) {
    sink(e.a);
    break;
  }
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final xs = [ItmInt(30, 20), ItmInt(source(), 20)];
  for (final e in xs) {
    sink(e.a);
    break;
  }
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final xs = [ItmString(sourceString(), 'c20'), ItmString('c30', 'c20')];
  for (final e in xs) {
    sinkString(e.a);
    break;
  }
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final xs = [ItmString('c30', 'c20'), ItmString(sourceString(), 'c20')];
  for (final e in xs) {
    sinkString(e.a);
    break;
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
