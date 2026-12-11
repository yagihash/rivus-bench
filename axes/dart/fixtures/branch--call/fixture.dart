import 'package:rivus_bench_rt/rt.dart';

// branch--call: for each type a flow function and its control, which differs from it in one line.

int chooseInt(bool c, int a, int b) {
  p('fixture.dart:5:5 chooseInt');
  if (c) {
    return a;
  }
  return b;
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final s = source();
  final r = chooseInt(true, s, 20);
  sink(r);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final s = source();
  final r = chooseInt(false, s, 20);
  sink(r);
}

String chooseString(bool c, String a, String b) {
  p('fixture.dart:27:8 chooseString');
  if (c) {
    return a;
  }
  return b;
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final s = sourceString();
  final r = chooseString(true, s, 'c20');
  sinkString(r);
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final s = sourceString();
  final r = chooseString(false, s, 'c20');
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
