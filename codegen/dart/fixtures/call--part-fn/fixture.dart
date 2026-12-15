import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// call--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {}

int onCellInt(int v) {
  p('fixture.dart:9:5 onCellInt');
  return v;
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final a = source();
  sink(_$CellIntCall(a));
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final a = source();
  sink(_$CellIntCall(20));
}

class CellString {}

String onCellString(String v) {
  p('fixture.dart:28:8 onCellString');
  return v;
}

void flow_string() {
  p('fixture.dart:33:6 flow_string');
  final a = sourceString();
  sinkString(_$CellStringCall(a));
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final a = sourceString();
  sinkString(_$CellStringCall('c20'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
