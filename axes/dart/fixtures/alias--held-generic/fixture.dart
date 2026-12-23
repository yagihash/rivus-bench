import 'package:rivus_bench_rt/rt.dart';

// alias--held-generic: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class TwoInt<E> {
  final E first;
  final E second;

  TwoInt(this.first, this.second);
}

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  final h = TwoInt<ObjInt>(a, b);
  h.first.val = source();
  sink(a.val);
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final a = ObjInt(20);
  final b = ObjInt(30);
  final h = TwoInt<ObjInt>(a, b);
  h.first.val = source();
  sink(b.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class TwoString<E> {
  final E first;
  final E second;

  TwoString(this.first, this.second);
}

void flow_string() {
  p('fixture.dart:49:6 flow_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  final h = TwoString<ObjString>(a, b);
  h.first.val = sourceString();
  sinkString(a.val);
}

void ctrl_string() {
  p('fixture.dart:58:6 ctrl_string');
  final a = ObjString('c20');
  final b = ObjString('c30');
  final h = TwoString<ObjString>(a, b);
  h.first.val = sourceString();
  sinkString(b.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
