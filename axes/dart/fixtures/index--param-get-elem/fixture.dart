import 'package:rivus_bench_rt/rt.dart';

// index--param-get-elem: for each type a flow function and its control, which differs from it in one line.

int getElInt(List<int> es) {
  p('fixture.dart:5:5 getElInt');
  if (es.isNotEmpty) {
    return es.elementAt(0);
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  sink(getElInt([source(), 20]));
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  sink(getElInt([20, source()]));
}

String getElString(List<String> es) {
  p('fixture.dart:23:8 getElString');
  if (es.isNotEmpty) {
    return es.elementAt(0);
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  sinkString(getElString([sourceString(), 'c20']));
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  sinkString(getElString(['c20', sourceString()]));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
