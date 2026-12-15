import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// call--part-mixin: for each unit a flow function and its control, which differs from it in one line.

class CellInt with _$CellIntMixin {
  int on(int v) {
    p('fixture.dart:8:7 CellInt.on');
    return v;
  }
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final c = CellInt();
  final a = source();
  sink(c.handle(a));
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final c = CellInt();
  final a = source();
  sink(c.handle(20));
}

class CellString with _$CellStringMixin {
  String on(String v) {
    p('fixture.dart:29:10 CellString.on');
    return v;
  }
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final c = CellString();
  final a = sourceString();
  sinkString(c.handle(a));
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final c = CellString();
  final a = sourceString();
  sinkString(c.handle('c20'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
