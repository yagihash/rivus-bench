import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// dispatch--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _$CellIntMixin {
  final int alpha;
  final int beta;

  CellInt({required this.alpha, required this.beta});
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt(alpha: source(), beta: 20);
  sink(c.lookup('alpha'));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final c = CellInt(alpha: source(), beta: 20);
  sink(c.lookup('beta'));
}

class CellString with _$CellStringMixin {
  final String alpha;
  final String beta;

  CellString({required this.alpha, required this.beta});
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final c = CellString(alpha: sourceString(), beta: 'c20');
  sinkString(c.lookup('alpha'));
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final c = CellString(alpha: sourceString(), beta: 'c20');
  sinkString(c.lookup('beta'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
