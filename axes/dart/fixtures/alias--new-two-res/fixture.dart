import 'package:rivus_bench_rt/rt.dart';

// alias--new-two-res: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

(ObjInt, ObjInt) twiceInt() {
  p('fixture.dart:11:18 twiceInt');
  final o = ObjInt(20);
  return (o, o);
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final (a, b) = twiceInt();
  final (c, d) = twiceInt();
  a.val = source();
  sink(b.val);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final (a, b) = twiceInt();
  final (c, d) = twiceInt();
  a.val = source();
  sink(d.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

(ObjString, ObjString) twiceString() {
  p('fixture.dart:39:24 twiceString');
  final o = ObjString('c20');
  return (o, o);
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final (a, b) = twiceString();
  final (c, d) = twiceString();
  a.val = sourceString();
  sinkString(b.val);
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  final (a, b) = twiceString();
  final (c, d) = twiceString();
  a.val = sourceString();
  sinkString(d.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
