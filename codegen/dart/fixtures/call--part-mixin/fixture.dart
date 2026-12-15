import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// call--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _CellIntMixin {
  int on(int v) {
    p('fixture.dart:8:7 CellInt.on');
    return v;
  }
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt();
  final a = source();
  final b = 20;
  sink(c.handle(a));
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final c = CellInt();
  final a = source();
  final b = 20;
  sink(c.handle(b));
}

class CellString with _CellStringMixin {
  String on(String v) {
    p('fixture.dart:31:10 CellString.on');
    return v;
  }
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final c = CellString();
  final a = sourceString();
  final b = 'c20';
  sinkString(c.handle(a));
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final c = CellString();
  final a = sourceString();
  final b = 'c20';
  sinkString(c.handle(b));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
