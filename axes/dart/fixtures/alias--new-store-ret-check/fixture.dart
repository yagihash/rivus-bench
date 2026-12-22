import 'package:rivus_bench_rt/rt.dart';

// alias--new-store-ret-check: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class HolderInt {
  ObjInt? o;
}

ObjInt buildInt(HolderInt b) {
  p('fixture.dart:15:8 buildInt');
  final o = ObjInt(20);
  b.o = o;
  return o;
}

void checkInt(ObjInt o) {
  p('fixture.dart:22:6 checkInt');
  sink(o.val);
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final b = HolderInt();
  final c = HolderInt();
  final x = buildInt(b);
  final y = buildInt(c);
  b.o!.val = source();
  checkInt(x);
}

void ctrl_int() {
  p('fixture.dart:37:6 ctrl_int');
  final b = HolderInt();
  final c = HolderInt();
  final x = buildInt(b);
  final y = buildInt(c);
  b.o!.val = source();
  checkInt(y);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  ObjString? o;
}

ObjString buildString(HolderString b) {
  p('fixture.dart:57:11 buildString');
  final o = ObjString('c20');
  b.o = o;
  return o;
}

void checkString(ObjString o) {
  p('fixture.dart:64:6 checkString');
  sinkString(o.val);
}

void flow_string() {
  p('fixture.dart:69:6 flow_string');
  final b = HolderString();
  final c = HolderString();
  final x = buildString(b);
  final y = buildString(c);
  b.o!.val = sourceString();
  checkString(x);
}

void ctrl_string() {
  p('fixture.dart:79:6 ctrl_string');
  final b = HolderString();
  final c = HolderString();
  final x = buildString(b);
  final y = buildString(c);
  b.o!.val = sourceString();
  checkString(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
