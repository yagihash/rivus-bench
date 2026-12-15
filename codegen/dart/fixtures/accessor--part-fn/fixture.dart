import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// accessor--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {
  final int v;
  final int w;

  CellInt(this.v, this.w);
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt(source(), 20);
  sink(_$CellIntGetV(c));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final c = CellInt(source(), 20);
  sink(_$CellIntGetW(c));
}

class CellString {
  final String v;
  final String w;

  CellString(this.v, this.w);
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final c = CellString(sourceString(), 'c20');
  sinkString(_$CellStringGetV(c));
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final c = CellString(sourceString(), 'c20');
  sinkString(_$CellStringGetW(c));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
