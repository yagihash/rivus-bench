import 'package:rivus_bench_rt/rt.dart';

// recv--static: for each type a flow function and its control, which differs from it in one line.

class UtilInt {
  static int pass(int v) {
    p('fixture.dart:6:14 UtilInt.pass');
    return v;
  }
}

void flow_int() {
  p('fixture.dart:12:6 flow_int');
  final s = source();
  final r = UtilInt.pass(s);
  sink(r);
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final s = source();
  final r = UtilInt.pass(20);
  sink(r);
}

class UtilString {
  static String pass(String v) {
    p('fixture.dart:27:17 UtilString.pass');
    return v;
  }
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final s = sourceString();
  final r = UtilString.pass(s);
  sinkString(r);
}

void ctrl_string() {
  p('fixture.dart:40:6 ctrl_string');
  final s = sourceString();
  final r = UtilString.pass('c20');
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
