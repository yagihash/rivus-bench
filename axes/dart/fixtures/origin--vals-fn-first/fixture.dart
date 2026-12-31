import 'package:rivus_bench_rt/rt.dart';

// origin--vals-fn-first: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int name;
  int tag;
  ObjInt(this.name, this.tag);
}

Iterable<ObjInt> valsInt(Map<String, ObjInt> m) => m.values; // @p 51-59 fixture.dart:11:18 valsInt

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30)};
  valsInt(m).first.name = s;
  sink(m['a']!.name);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30)};
  valsInt(m).first.name = s;
  sink(m2['a']!.name);
}

void ctrl2_int() {
  p('fixture.dart:33:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  final m2 = {'a': ObjInt(30, 30)};
  valsInt(m).first.name = k;
  sink(m['a']!.name);
}

class ObjString {
  String name;
  String tag;
  ObjString(this.name, this.tag);
}

Iterable<ObjString> valsString(Map<String, ObjString> m) => m.values; // @p 60-68 fixture.dart:49:21 valsString

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30')};
  valsString(m).first.name = s;
  sinkString(m['a']!.name);
}

void ctrl_string() {
  p('fixture.dart:61:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30')};
  valsString(m).first.name = s;
  sinkString(m2['a']!.name);
}

void ctrl2_string() {
  p('fixture.dart:71:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  final m2 = {'a': ObjString('c30', 'c30')};
  valsString(m).first.name = k;
  sinkString(m['a']!.name);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
