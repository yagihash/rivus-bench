import 'package:rivus_bench_rt/rt.dart';

// recv--local: for each type a flow function and its control, which differs from it in one line.

class CellInt {
  final int v;
  CellInt(this.v);

  int get() {
    p('fixture.dart:9:7 CellInt.get');
    return v;
  }
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final a = CellInt(source());
  final b = CellInt(20);
  final r = a.get();
  sink(r);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final a = CellInt(source());
  final b = CellInt(20);
  final r = b.get();
  sink(r);
}

class CellString {
  final String v;
  CellString(this.v);

  String get() {
    p('fixture.dart:35:10 CellString.get');
    return v;
  }
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final a = CellString(sourceString());
  final b = CellString('c20');
  final r = a.get();
  sinkString(r);
}

void ctrl_string() {
  p('fixture.dart:49:6 ctrl_string');
  final a = CellString(sourceString());
  final b = CellString('c20');
  final r = b.get();
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
