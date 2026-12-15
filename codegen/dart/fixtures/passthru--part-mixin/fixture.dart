import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// passthru--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _CellIntMixin {}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final c = CellInt();
  final a = source();
  final b = 20;
  sink(c.thru(a));
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final c = CellInt();
  final a = source();
  final b = 20;
  sink(c.thru(b));
}

class CellString with _CellStringMixin {}

void flow_string() {
  p('fixture.dart:27:6 flow_string');
  final c = CellString();
  final a = sourceString();
  final b = 'c20';
  sinkString(c.thru(a));
}

void ctrl_string() {
  p('fixture.dart:35:6 ctrl_string');
  final c = CellString();
  final a = sourceString();
  final b = 'c20';
  sinkString(c.thru(b));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
