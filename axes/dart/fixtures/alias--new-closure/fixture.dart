import 'package:rivus_bench_rt/rt.dart';

// alias--new-closure: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class HolderInt {
  void Function(int)? f;
}

ObjInt registerInt(HolderInt h) {
  p('fixture.dart:15:8 registerInt');
  final o = ObjInt(20);
  h.f = (int x) {
    p('fixture.dart:18:9 func-lit');
    o.val = x;
  };
  return o;
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final h = HolderInt();
  final k = HolderInt();
  final x = registerInt(h);
  final y = registerInt(k);
  h.f!(source());
  sink(x.val);
}

void ctrl_int() {
  p('fixture.dart:35:6 ctrl_int');
  final h = HolderInt();
  final k = HolderInt();
  final x = registerInt(h);
  final y = registerInt(k);
  h.f!(source());
  sink(y.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  void Function(String)? f;
}

ObjString registerString(HolderString h) {
  p('fixture.dart:55:11 registerString');
  final o = ObjString('c20');
  h.f = (String x) {
    p('fixture.dart:58:9 func-lit');
    o.val = x;
  };
  return o;
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final h = HolderString();
  final k = HolderString();
  final x = registerString(h);
  final y = registerString(k);
  h.f!(sourceString());
  sinkString(x.val);
}

void ctrl_string() {
  p('fixture.dart:75:6 ctrl_string');
  final h = HolderString();
  final k = HolderString();
  final x = registerString(h);
  final y = registerString(k);
  h.f!(sourceString());
  sinkString(y.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
