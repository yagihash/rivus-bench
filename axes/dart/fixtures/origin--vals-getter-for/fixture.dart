import 'package:rivus_bench_rt/rt.dart';

// origin--vals-getter-for: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int name;
  int tag;
  ObjInt(this.name, this.tag);
}

class RInt {
  final Map<String, ObjInt> m;
  RInt(this.m);
  Iterable<ObjInt> get all => m.values; // @p 30-38 fixture.dart:14:24 RInt.all
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final s = source();
  final k = 20;
  final r = RInt({'a': ObjInt(30, 30)});
  final r2 = RInt({'a': ObjInt(30, 30)});
  for (final e in r.all) {
    e.name = s;
  }
  sink(r.m['a']!.name);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final s = source();
  final k = 20;
  final r = RInt({'a': ObjInt(30, 30)});
  final r2 = RInt({'a': ObjInt(30, 30)});
  for (final e in r.all) {
    e.name = s;
  }
  sink(r2.m['a']!.name);
}

void ctrl2_int() {
  p('fixture.dart:41:6 ctrl2_int');
  final s = source();
  final k = 20;
  final r = RInt({'a': ObjInt(30, 30)});
  final r2 = RInt({'a': ObjInt(30, 30)});
  for (final e in r.all) {
    e.name = k;
  }
  sink(r.m['a']!.name);
}

class ObjString {
  String name;
  String tag;
  ObjString(this.name, this.tag);
}

class RString {
  final Map<String, ObjString> m;
  RString(this.m);
  Iterable<ObjString> get all => m.values; // @p 33-41 fixture.dart:62:27 RString.all
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString({'a': ObjString('c30', 'c30')});
  final r2 = RString({'a': ObjString('c30', 'c30')});
  for (final e in r.all) {
    e.name = s;
  }
  sinkString(r.m['a']!.name);
}

void ctrl_string() {
  p('fixture.dart:77:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString({'a': ObjString('c30', 'c30')});
  final r2 = RString({'a': ObjString('c30', 'c30')});
  for (final e in r.all) {
    e.name = s;
  }
  sinkString(r2.m['a']!.name);
}

void ctrl2_string() {
  p('fixture.dart:89:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final r = RString({'a': ObjString('c30', 'c30')});
  final r2 = RString({'a': ObjString('c30', 'c30')});
  for (final e in r.all) {
    e.name = k;
  }
  sinkString(r.m['a']!.name);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
