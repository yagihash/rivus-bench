import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// copy--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {
  final int v;
  final int w;

  CellInt(this.v, this.w);
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt(source(), 20);
  final d = _$CellIntDup(c);
  sink(d.v);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final c = CellInt(source(), 20);
  final d = _$CellIntDup(c);
  sink(d.w);
}

class CellString {
  final String v;
  final String w;

  CellString(this.v, this.w);
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final c = CellString(sourceString(), 'c20');
  final d = _$CellStringDup(c);
  sinkString(d.v);
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final c = CellString(sourceString(), 'c20');
  final d = _$CellStringDup(c);
  sinkString(d.w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
