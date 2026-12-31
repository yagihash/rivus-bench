import 'package:rivus_bench_rt/rt.dart';

// origin--vals-tolist: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int name;
  int tag;
  ObjInt(this.name, this.tag);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  for (final e in m.values.toList()) {
    e.name = s;
  }
  sink(m['a']!.name);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  for (final e in m.values.toList()) {
    e.name = s;
  }
  sink(m['a']!.tag);
}

void ctrl2_int() {
  p('fixture.dart:33:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = {'a': ObjInt(30, 30)};
  for (final e in m.values.toList()) {
    e.name = k;
  }
  sink(m['a']!.name);
}

class ObjString {
  String name;
  String tag;
  ObjString(this.name, this.tag);
}

void flow_string() {
  p('fixture.dart:50:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  for (final e in m.values.toList()) {
    e.name = s;
  }
  sinkString(m['a']!.name);
}

void ctrl_string() {
  p('fixture.dart:61:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  for (final e in m.values.toList()) {
    e.name = s;
  }
  sinkString(m['a']!.tag);
}

void ctrl2_string() {
  p('fixture.dart:72:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': ObjString('c30', 'c30')};
  for (final e in m.values.toList()) {
    e.name = k;
  }
  sinkString(m['a']!.name);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
