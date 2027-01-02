import 'package:rivus_bench_rt/rt.dart';

// bystander--values: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class IdleInt extends Iterable<int> {
  @override
  Iterator<int> get iterator => <int>[].iterator; // @p 32-48 fixture.dart:12:21 IdleInt.iterator
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final m = {'a': o};
  for (final x in m.values) {
    x.a = s;
  }
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final m = {'a': o};
  for (final x in m.values) {
    x.a = s;
  }
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:41:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final m = {'a': o};
  for (final x in m.values) {
    x.a = k;
  }
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class IdleString extends Iterable<int> {
  @override
  Iterator<int> get iterator => <int>[].iterator; // @p 32-48 fixture.dart:61:21 IdleString.iterator
}

void flow_string() {
  p('fixture.dart:64:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': o};
  for (final x in m.values) {
    x.a = s;
  }
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:77:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': o};
  for (final x in m.values) {
    x.a = s;
  }
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:90:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final m = {'a': o};
  for (final x in m.values) {
    x.a = k;
  }
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
