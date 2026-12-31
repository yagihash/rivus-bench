import 'package:rivus_bench_rt/rt.dart';

// origin--vals-getter-list: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int name;
  int tag;
  ObjInt(this.name, this.tag);
}

class RInt {
  final List<ObjInt> es;
  RInt(this.es);
  List<ObjInt> get all => es; // @p 26-28 fixture.dart:14:20 RInt.all
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final s = source();
  final k = 20;
  final r = RInt([ObjInt(30, 30)]);
  final r2 = RInt([ObjInt(30, 30)]);
  r.all.first.name = s;
  sink(r.es[0].name);
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final s = source();
  final k = 20;
  final r = RInt([ObjInt(30, 30)]);
  final r2 = RInt([ObjInt(30, 30)]);
  r.all.first.name = s;
  sink(r2.es[0].name);
}

void ctrl2_int() {
  p('fixture.dart:37:6 ctrl2_int');
  final s = source();
  final k = 20;
  final r = RInt([ObjInt(30, 30)]);
  final r2 = RInt([ObjInt(30, 30)]);
  r.all.first.name = k;
  sink(r.es[0].name);
}

class ObjString {
  String name;
  String tag;
  ObjString(this.name, this.tag);
}

class RString {
  final List<ObjString> es;
  RString(this.es);
  List<ObjString> get all => es; // @p 29-31 fixture.dart:56:23 RString.all
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString([ObjString('c30', 'c30')]);
  final r2 = RString([ObjString('c30', 'c30')]);
  r.all.first.name = s;
  sinkString(r.es[0].name);
}

void ctrl_string() {
  p('fixture.dart:69:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString([ObjString('c30', 'c30')]);
  final r2 = RString([ObjString('c30', 'c30')]);
  r.all.first.name = s;
  sinkString(r2.es[0].name);
}

void ctrl2_string() {
  p('fixture.dart:79:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString([ObjString('c30', 'c30')]);
  final r2 = RString([ObjString('c30', 'c30')]);
  r.all.first.name = k;
  sinkString(r.es[0].name);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
