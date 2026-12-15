import 'package:rivus_bench_rt/rt.dart';

// lookup--find: for each type a flow function and its control, which differs from it in one line.

int findInt(List<(String, int)> es, String want) {
  p('fixture.dart:5:5 findInt');
  for (final e in es) {
    if (e.$1 == want) {
      return e.$2;
    }
  }
  return 30;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final es = [('a', source()), ('b', 20)];
  sink(findInt(es, 'a'));
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final es = [('a', source()), ('b', 20)];
  sink(findInt(es, 'b'));
}

String findString(List<(String, String)> es, String want) {
  p('fixture.dart:27:8 findString');
  for (final e in es) {
    if (e.$1 == want) {
      return e.$2;
    }
  }
  return 'c30';
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final es = [('a', sourceString()), ('b', 'c20')];
  sinkString(findString(es, 'a'));
}

void ctrl_string() {
  p('fixture.dart:43:6 ctrl_string');
  final es = [('a', sourceString()), ('b', 'c20')];
  sinkString(findString(es, 'b'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
