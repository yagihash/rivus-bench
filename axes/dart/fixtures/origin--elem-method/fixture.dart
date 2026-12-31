import 'package:rivus_bench_rt/rt.dart';

// origin--elem-method: for each type a flow function and two controls, each of which differs from it in one line.

class EInt {
  int b;
  EInt(this.b);
}

class LInt {
  final List<EInt> es;
  LInt(this.es);

  EInt at(int i) {
    p('fixture.dart:14:8 LInt.at');
    return es[i];
  }
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final s = source();
  final k = 20;
  final h = LInt([EInt(30), EInt(30)]);
  h.at(0).b = s;
  sink(h.es[0].b);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final s = source();
  final k = 20;
  final h = LInt([EInt(30), EInt(30)]);
  h.at(0).b = s;
  sink(h.es[1].b);
}

void ctrl2_int() {
  p('fixture.dart:38:6 ctrl2_int');
  final s = source();
  final k = 20;
  final h = LInt([EInt(30), EInt(30)]);
  h.at(0).b = k;
  sink(h.es[0].b);
}

class EString {
  String b;
  EString(this.b);
}

class LString {
  final List<EString> es;
  LString(this.es);

  EString at(int i) {
    p('fixture.dart:56:11 LString.at');
    return es[i];
  }
}

void flow_string() {
  p('fixture.dart:62:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final h = LString([EString('c30'), EString('c30')]);
  h.at(0).b = s;
  sinkString(h.es[0].b);
}

void ctrl_string() {
  p('fixture.dart:71:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final h = LString([EString('c30'), EString('c30')]);
  h.at(0).b = s;
  sinkString(h.es[1].b);
}

void ctrl2_string() {
  p('fixture.dart:80:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final h = LString([EString('c30'), EString('c30')]);
  h.at(0).b = k;
  sinkString(h.es[0].b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
