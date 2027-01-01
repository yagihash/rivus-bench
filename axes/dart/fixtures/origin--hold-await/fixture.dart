import 'package:rivus_bench_rt/rt.dart';

// origin--hold-await: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

Future<void> flow_int() async {
  p('fixture.dart:10:14 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final x = await Future.value(o);
  x.a = s;
  sink(o.a);
}

Future<void> ctrl_int() async {
  p('fixture.dart:21:14 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final x = await Future.value(o);
  x.a = s;
  sink(o2.a);
}

Future<void> ctrl2_int() async {
  p('fixture.dart:32:14 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final x = await Future.value(o);
  x.a = k;
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

Future<void> flow_string() async {
  p('fixture.dart:48:14 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final x = await Future.value(o);
  x.a = s;
  sinkString(o.a);
}

Future<void> ctrl_string() async {
  p('fixture.dart:59:14 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final x = await Future.value(o);
  x.a = s;
  sinkString(o2.a);
}

Future<void> ctrl2_string() async {
  p('fixture.dart:70:14 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final x = await Future.value(o);
  x.a = k;
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
