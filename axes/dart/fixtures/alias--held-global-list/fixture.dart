import 'package:rivus_bench_rt/rt.dart';

// alias--held-global-list: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

final listInt = <ObjInt>[];

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  listInt..clear()..add(a)..add(b);
  listInt[0].val = source();
  sink(a.val);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  listInt..clear()..add(a)..add(b);
  listInt[0].val = source();
  sink(b.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

final listString = <ObjString>[];

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  listString..clear()..add(a)..add(b);
  listString[0].val = sourceString();
  sinkString(a.val);
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  listString..clear()..add(a)..add(b);
  listString[0].val = sourceString();
  sinkString(b.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
