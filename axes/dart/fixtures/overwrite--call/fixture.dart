import 'package:rivus_bench_rt/rt.dart';

// overwrite--call: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v = 30;
}

void clearInt(BoxInt o) {
  p('fixture.dart:9:6 clearInt');
  o.v = 20;
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final o = BoxInt();
  o.v = source();
  final y = o.v;
  clearInt(o);
  sink(y);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final o = BoxInt();
  o.v = source();
  final y = o.v;
  clearInt(o);
  sink(o.v);
}

class BoxString {
  String v = 'c30';
}

void clearString(BoxString o) {
  p('fixture.dart:36:6 clearString');
  o.v = 'c20';
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final o = BoxString();
  o.v = sourceString();
  final y = o.v;
  clearString(o);
  sinkString(y);
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  final o = BoxString();
  o.v = sourceString();
  final y = o.v;
  clearString(o);
  sinkString(o.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
