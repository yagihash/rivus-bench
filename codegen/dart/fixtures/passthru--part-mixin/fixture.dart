import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// passthru--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _$CellIntMixin {}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final c = CellInt();
  final a = source();
  sink(c.thru(a));
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  final c = CellInt();
  final a = source();
  sink(c.thru(20));
}

class CellString with _$CellStringMixin {}

void flow_string() {
  p('fixture.dart:25:6 flow_string');
  final c = CellString();
  final a = sourceString();
  sinkString(c.thru(a));
}

void ctrl_string() {
  p('fixture.dart:32:6 ctrl_string');
  final c = CellString();
  final a = sourceString();
  sinkString(c.thru('c20'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
