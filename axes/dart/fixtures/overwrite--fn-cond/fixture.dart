import 'package:rivus_bench_rt/rt.dart';

// overwrite--fn-cond: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int v;
  BoxInt(this.v);
}

void noteInt(BoxInt o) {
  p('fixture.dart:10:6 noteInt');
  StringBuffer().write(o.v);
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final b = BoxInt(source());
  noteInt(b);
  final k = 0;
  if (k > 0) {
    b.v = 30;
  }
  sink(b.v);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final b = BoxInt(source());
  noteInt(b);
  final k = 1;
  if (k > 0) {
    b.v = 30;
  }
  sink(b.v);
}

class BoxString {
  String v;
  BoxString(this.v);
}

void noteString(BoxString o) {
  p('fixture.dart:42:6 noteString');
  StringBuffer().write(o.v);
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final b = BoxString(sourceString());
  noteString(b);
  final k = 0;
  if (k > 0) {
    b.v = 'c30';
  }
  sinkString(b.v);
}

void ctrl_string() {
  p('fixture.dart:58:6 ctrl_string');
  final b = BoxString(sourceString());
  noteString(b);
  final k = 1;
  if (k > 0) {
    b.v = 'c30';
  }
  sinkString(b.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
