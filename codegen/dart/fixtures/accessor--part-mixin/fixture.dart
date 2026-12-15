import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// accessor--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _$CellIntMixin {
  final int _v;
  final int _w;

  CellInt(this._v, this._w);
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt(source(), 20);
  sink(c.v);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final c = CellInt(source(), 20);
  sink(c.w);
}

class CellString with _$CellStringMixin {
  final String _v;
  final String _w;

  CellString(this._v, this._w);
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final c = CellString(sourceString(), 'c20');
  sinkString(c.v);
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final c = CellString(sourceString(), 'c20');
  sinkString(c.w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
