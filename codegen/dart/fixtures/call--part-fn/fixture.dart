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
  final b = 20;
  sink(_CellIntCall(a));
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final a = source();
  final b = 20;
  sink(_CellIntCall(b));
}

class CellString {}

String onCellString(String v) {
  p('fixture.dart:30:8 onCellString');
  return v;
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final a = sourceString();
  final b = 'c20';
  sinkString(_CellStringCall(a));
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final a = sourceString();
  final b = 'c20';
  sinkString(_CellStringCall(b));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
