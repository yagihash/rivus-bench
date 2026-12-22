import 'package:rivus_bench_rt/rt.dart';

// alias--new-self-check: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  void Function(int)? f;

  ObjInt(this.val);
}

ObjInt buildInt() {
  p('fixture.dart:12:8 buildInt');
  final s = ObjInt(20);
  s.f = (int x) {
    p('fixture.dart:15:9 func-lit');
    s.val = x;
  };
  return s;
}

void checkInt(ObjInt o) {
  p('fixture.dart:22:6 checkInt');
  sink(o.val);
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final s = buildInt();
  final t = buildInt();
  s.f!(source());
  checkInt(s);
}

void ctrl_int() {
  p('fixture.dart:35:6 ctrl_int');
  final s = buildInt();
  final t = buildInt();
  s.f!(source());
  checkInt(t);
}

class ObjString {
  String val;
  void Function(String)? f;

  ObjString(this.val);
}

ObjString buildString() {
  p('fixture.dart:50:11 buildString');
  final s = ObjString('c20');
  s.f = (String x) {
    p('fixture.dart:53:9 func-lit');
    s.val = x;
  };
  return s;
}

void checkString(ObjString o) {
  p('fixture.dart:60:6 checkString');
  sinkString(o.val);
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final s = buildString();
  final t = buildString();
  s.f!(sourceString());
  checkString(s);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  final s = buildString();
  final t = buildString();
  s.f!(sourceString());
  checkString(t);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
