import 'package:rivus_bench_rt/rt.dart';

// origin--reg-set-all: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final xs = <ObjInt>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = s;
  }
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final xs = <ObjInt>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = s;
  }
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:38:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final xs = <ObjInt>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = k;
  }
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

void flow_string() {
  p('fixture.dart:57:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final xs = <ObjString>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = s;
  }
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final xs = <ObjString>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = s;
  }
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:85:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final xs = <ObjString>{};
  xs.addAll([o]);
  for (final x in xs) {
    x.a = k;
  }
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
