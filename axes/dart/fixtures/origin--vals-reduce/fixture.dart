import 'package:rivus_bench_rt/rt.dart';

// origin--vals-reduce: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int name;
  int tag;
  ObjInt(this.name, this.tag);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  m.values.reduce((a, b) => a).name = s; // @p 28-29 fixture.dart:17:19 func-lit
  sink(m['a']!.name);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  m.values.reduce((a, b) => a).name = s; // @p 28-29 fixture.dart:27:19 func-lit
  sink(m2['a']!.name);
}

void ctrl2_int() {
  p('fixture.dart:31:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30), 'b': ObjInt(30, 30)};
  m.values.reduce((a, b) => a).name = k; // @p 28-29 fixture.dart:37:19 func-lit
  sink(m['a']!.name);
}

class ObjString {
  String name;
  String tag;
  ObjString(this.name, this.tag);
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  m.values.reduce((a, b) => a).name = s; // @p 28-29 fixture.dart:53:19 func-lit
  sinkString(m['a']!.name);
}

void ctrl_string() {
  p('fixture.dart:57:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  m.values.reduce((a, b) => a).name = s; // @p 28-29 fixture.dart:63:19 func-lit
  sinkString(m2['a']!.name);
}

void ctrl2_string() {
  p('fixture.dart:67:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30'), 'b': ObjString('c30', 'c30')};
  m.values.reduce((a, b) => a).name = k; // @p 28-29 fixture.dart:73:19 func-lit
  sinkString(m['a']!.name);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
