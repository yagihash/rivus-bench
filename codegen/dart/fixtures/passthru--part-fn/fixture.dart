import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// passthru--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final a = source();
  final b = 20;
  sink(_CellIntThru(a));
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  final a = source();
  final b = 20;
  sink(_CellIntThru(b));
}

class CellString {}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  final a = sourceString();
  final b = 'c20';
  sinkString(_CellStringThru(a));
}

void ctrl_string() {
  p('fixture.dart:32:6 ctrl_string');
  final a = sourceString();
  final b = 'c20';
  sinkString(_CellStringThru(b));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
