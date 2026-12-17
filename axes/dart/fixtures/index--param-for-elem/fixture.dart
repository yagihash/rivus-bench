import 'package:rivus_bench_rt/rt.dart';

// index--param-for-elem: for each type a flow function and its control, which differs from it in one line.

int forElInt(List<int> es) {
  p('fixture.dart:5:5 forElInt');
  for (final e in es) {
    return e;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  sink(forElInt([source(), 20]));
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  sink(forElInt([20, source()]));
}

String forElString(List<String> es) {
  p('fixture.dart:23:8 forElString');
  for (final e in es) {
    return e;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  sinkString(forElString([sourceString(), 'c20']));
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  sinkString(forElString(['c20', sourceString()]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
