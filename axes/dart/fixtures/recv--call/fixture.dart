import 'package:rivus_bench_rt/rt.dart';

// recv--call: for each type a flow function and its control, which differs from it in one line.

class CellInt {
  final int v;
  CellInt(this.v);

  int get() {
    p('fixture.dart:9:7 CellInt.get');
    return v;
  }
}

int readInt(CellInt c) {
  p('fixture.dart:15:5 readInt');
  return c.get();
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final a = CellInt(source());
  final b = CellInt(20);
  final r = readInt(a);
  sink(r);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final a = CellInt(source());
  final b = CellInt(20);
  final r = readInt(b);
  sink(r);
}

class CellString {
  final String v;
  CellString(this.v);

  String get() {
    p('fixture.dart:40:10 CellString.get');
    return v;
  }
}

String readString(CellString c) {
  p('fixture.dart:46:8 readString');
  return c.get();
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final a = CellString(sourceString());
  final b = CellString('c20');
  final r = readString(a);
  sinkString(r);
}

void ctrl_string() {
  p('fixture.dart:59:6 ctrl_string');
  final a = CellString(sourceString());
  final b = CellString('c20');
  final r = readString(b);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
