import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// passthru--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final a = source();
  sink(_$CellIntThru(a));
}

void ctrl_int() {
  p('fixture.dart:15:6 ctrl_int');
  final a = source();
  sink(_$CellIntThru(20));
}

class CellString {}

void flow_string() {
  p('fixture.dart:23:6 flow_string');
  final a = sourceString();
  sinkString(_$CellStringThru(a));
}

void ctrl_string() {
  p('fixture.dart:29:6 ctrl_string');
  final a = sourceString();
  sinkString(_$CellStringThru('c20'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
