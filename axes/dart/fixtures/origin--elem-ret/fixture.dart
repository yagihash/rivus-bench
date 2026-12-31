import 'package:rivus_bench_rt/rt.dart';

// origin--elem-ret: for each type a flow function and two controls, each of which differs from it in one line.

class EInt {
  int b;
  EInt(this.b);
}

EInt pickInt(List<EInt> q) {
  p('fixture.dart:10:6 pickInt');
  return q[0];
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final s = source();
  final k = 20;
  final m = [EInt(30), EInt(30)];
  pickInt(m).b = s;
  sink(m[0].b);
}

void ctrl_int() {
  p('fixture.dart:24:6 ctrl_int');
  final s = source();
  final k = 20;
  final m = [EInt(30), EInt(30)];
  pickInt(m).b = s;
  sink(m[1].b);
}

void ctrl2_int() {
  p('fixture.dart:33:6 ctrl2_int');
  final s = source();
  final k = 20;
  final m = [EInt(30), EInt(30)];
  pickInt(m).b = k;
  sink(m[0].b);
}

class EString {
  String b;
  EString(this.b);
}

EString pickString(List<EString> q) {
  p('fixture.dart:47:9 pickString');
  return q[0];
}

void flow_string() {
  p('fixture.dart:52:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final m = [EString('c30'), EString('c30')];
  pickString(m).b = s;
  sinkString(m[0].b);
}

void ctrl_string() {
  p('fixture.dart:61:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final m = [EString('c30'), EString('c30')];
  pickString(m).b = s;
  sinkString(m[1].b);
}

void ctrl2_string() {
  p('fixture.dart:70:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final m = [EString('c30'), EString('c30')];
  pickString(m).b = k;
  sinkString(m[0].b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
