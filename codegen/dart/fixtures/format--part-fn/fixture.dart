import 'package:rivus_bench_rt/rt.dart';

import 'dart:convert';

part 'fixture.g.dart';

// format--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {
  final int v;

  CellInt(this.v);
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final a = source();
  final b = 20;
  final c = CellInt(a);
  final s = _CellIntFormat(c);
  final out = jsonDecode(s.substring(2)) as int;
  sink(out);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final a = source();
  final b = 20;
  final c = CellInt(b);
  final s = _CellIntFormat(c);
  final out = jsonDecode(s.substring(2)) as int;
  sink(out);
}

class CellString {
  final String v;

  CellString(this.v);
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final a = sourceString();
  final b = 'c20';
  final c = CellString(a);
  final s = _CellStringFormat(c);
  final out = jsonDecode(s.substring(2)) as String;
  sinkString(out);
}

void ctrl_string() {
  p('fixture.dart:51:6 ctrl_string');
  final a = sourceString();
  final b = 'c20';
  final c = CellString(b);
  final s = _CellStringFormat(c);
  final out = jsonDecode(s.substring(2)) as String;
  sinkString(out);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
