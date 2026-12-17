import 'package:rivus_bench_rt/rt.dart';

// index--param-next-elem: for each type a flow function and its control, which differs from it in one line.

int nextElInt(List<int> es) {
  p('fixture.dart:5:5 nextElInt');
  final it = es.iterator;
  if (it.moveNext()) {
    return it.current;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final es = List<int>.of([source(), 20]);
  sink(nextElInt(es));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final es = List<int>.of([20, source()]);
  sink(nextElInt(es));
}

String nextElString(List<String> es) {
  p('fixture.dart:26:8 nextElString');
  final it = es.iterator;
  if (it.moveNext()) {
    return it.current;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final es = List<String>.of([sourceString(), 'c20']);
  sinkString(nextElString(es));
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  final es = List<String>.of(['c20', sourceString()]);
  sinkString(nextElString(es));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
