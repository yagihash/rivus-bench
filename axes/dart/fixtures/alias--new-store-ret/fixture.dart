import 'package:rivus_bench_rt/rt.dart';

// alias--new-store-ret: for each type a flow function and its control, which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final b = HolderInt();
  final c = HolderInt();
  final x = buildInt(b);
  final y = buildInt(c);
  b.o!.val = source();
  sink(x.val);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final b = HolderInt();
  final c = HolderInt();
  final x = buildInt(b);
  final y = buildInt(c);
  b.o!.val = source();
  sink(y.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  ObjString? o;
}

ObjString buildString(HolderString b) {
  p('fixture.dart:52:11 buildString');
  final o = ObjString('c20');
  b.o = o;
  return o;
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final b = HolderString();
  final c = HolderString();
  final x = buildString(b);
  final y = buildString(c);
  b.o!.val = sourceString();
  sinkString(x.val);
}

void ctrl_string() {
  p('fixture.dart:69:6 ctrl_string');
  final b = HolderString();
  final c = HolderString();
  final x = buildString(b);
  final y = buildString(c);
  b.o!.val = sourceString();
  sinkString(y.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
