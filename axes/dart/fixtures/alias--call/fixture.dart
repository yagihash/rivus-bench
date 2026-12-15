import 'package:rivus_bench_rt/rt.dart';

// alias--call: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v;

  BoxInt(this.v);
}

void setInt(BoxInt o, int v) {
  p('fixture.dart:11:6 setInt');
  o.v = v;
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final a = BoxInt(20);
  final b = BoxInt(30);
  final p = a;
  setInt(p, source());
  sink(a.v);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final a = BoxInt(20);
  final b = BoxInt(30);
  final p = a;
  setInt(p, source());
  sink(b.v);
}

class BoxString {
  String v;

  BoxString(this.v);
}

void setString(BoxString o, String v) {
  p('fixture.dart:40:6 setString');
  o.v = v;
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final a = BoxString('c20');
  final b = BoxString('c30');
  final p = a;
  setString(p, sourceString());
  sinkString(a.v);
}

void ctrl_string() {
  p('fixture.dart:54:6 ctrl_string');
  final a = BoxString('c20');
  final b = BoxString('c30');
  final p = a;
  setString(p, sourceString());
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
