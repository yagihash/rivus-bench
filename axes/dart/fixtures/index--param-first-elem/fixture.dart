import 'package:rivus_bench_rt/rt.dart';

// index--param-first-elem: for each type a flow function and its control, which differs from it in one line.

int firstElInt(List<int> es) {
  p('fixture.dart:5:5 firstElInt');
  if (es.isNotEmpty) {
    return es.first;
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final es = List<int>.of([source(), 20]);
  sink(firstElInt(es));
}

void ctrl_int() {
  p('fixture.dart:19:6 ctrl_int');
  final es = List<int>.of([20, source()]);
  sink(firstElInt(es));
}

String firstElString(List<String> es) {
  p('fixture.dart:25:8 firstElString');
  if (es.isNotEmpty) {
    return es.first;
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final es = List<String>.of([sourceString(), 'c20']);
  sinkString(firstElString(es));
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final es = List<String>.of(['c20', sourceString()]);
  sinkString(firstElString(es));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
