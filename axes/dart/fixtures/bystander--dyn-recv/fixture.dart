import 'package:rivus_bench_rt/rt.dart';

// bystander--dyn-recv: for each type a flow function and its control, which differs from it in one line.

int pickInt(dynamic l) {
  p('fixture.dart:5:5 pickInt');
  return l.first;
}

class IdleInt {
  int get first {
    p('fixture.dart:11:11 IdleInt.first');
    return 20;
  }
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  sink(pickInt([source(), 20]));
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  sink(pickInt([20, source()]));
}

String pickString(dynamic l) {
  p('fixture.dart:27:8 pickString');
  return l.first;
}

class IdleString {
  String get first {
    p('fixture.dart:33:14 IdleString.first');
    return 'c20';
  }
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  sinkString(pickString([sourceString(), 'c20']));
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  sinkString(pickString(['c20', sourceString()]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
