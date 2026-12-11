import 'package:rivus_bench_rt/rt.dart';

// field--call: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int a = 20;
  int b = 30;
}

void storeInt(BoxInt o, int v) {
  p('fixture.dart:10:6 storeInt');
  o.a = v;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final o = BoxInt();
  storeInt(o, source());
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final o = BoxInt();
  storeInt(o, source());
  sink(o.b);
}

class BoxString {
  String a = 'c20';
  String b = 'c30';
}

void storeString(BoxString o, String v) {
  p('fixture.dart:34:6 storeString');
  o.a = v;
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final o = BoxString();
  storeString(o, sourceString());
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:46:6 ctrl_string');
  final o = BoxString();
  storeString(o, sourceString());
  sinkString(o.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
