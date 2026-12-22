import 'package:rivus_bench_rt/rt.dart';

// alias--new-loop: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

void fillInt(List<ObjInt> xs, List<ObjInt> ys) {
  p('fixture.dart:11:6 fillInt');
  for (var i = 0; i < 2; i++) {
    final o = ObjInt(20);
    xs.add(o);
    ys.add(o);
  }
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final xs = <ObjInt>[];
  final ys = <ObjInt>[];
  fillInt(xs, ys);
  xs[0].val = source();
  sink(ys[0].val);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final xs = <ObjInt>[];
  final ys = <ObjInt>[];
  fillInt(xs, ys);
  xs[0].val = source();
  sink(ys[1].val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

void fillString(List<ObjString> xs, List<ObjString> ys) {
  p('fixture.dart:44:6 fillString');
  for (var i = 0; i < 2; i++) {
    final o = ObjString('c20');
    xs.add(o);
    ys.add(o);
  }
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  final xs = <ObjString>[];
  final ys = <ObjString>[];
  fillString(xs, ys);
  xs[0].val = sourceString();
  sinkString(ys[0].val);
}

void ctrl_string() {
  p('fixture.dart:62:6 ctrl_string');
  final xs = <ObjString>[];
  final ys = <ObjString>[];
  fillString(xs, ys);
  xs[0].val = sourceString();
  sinkString(ys[1].val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
