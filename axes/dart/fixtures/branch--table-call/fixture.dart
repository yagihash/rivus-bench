import 'package:rivus_bench_rt/rt.dart';

// branch--table-call: for each type a flow function and its control, which differs from it in one line.

class HoldInt {
  int a;
  int b;
  HoldInt(this.a, this.b);
}

class HdlInt {
  final String name;
  final void Function(HoldInt, int) fn;
  HdlInt(this.name, this.fn);
}

void setInt(HoldInt o, int v) {
  p('fixture.dart:17:6 setInt');
  o.a = v;
}

void clrInt(HoldInt o, int v) {
  p('fixture.dart:22:6 clrInt');
  o.a = 30;
}

void runInt(List<HdlInt> hs, String name, HoldInt o, int v) {
  p('fixture.dart:27:6 runInt');
  for (final h in hs) {
    if (h.name == name) {
      h.fn(o, v);
    }
  }
}

void flow_int() {
  p('fixture.dart:36:6 flow_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  runInt(hs, 'set', o, source());
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:44:6 ctrl_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  runInt(hs, 'clr', o, source());
  sink(o.a);
}

class HoldString {
  String a;
  String b;
  HoldString(this.a, this.b);
}

class HdlString {
  final String name;
  final void Function(HoldString, String) fn;
  HdlString(this.name, this.fn);
}

void setString(HoldString o, String v) {
  p('fixture.dart:64:6 setString');
  o.a = v;
}

void clrString(HoldString o, String v) {
  p('fixture.dart:69:6 clrString');
  o.a = 'c30';
}

void runString(List<HdlString> hs, String name, HoldString o, String v) {
  p('fixture.dart:74:6 runString');
  for (final h in hs) {
    if (h.name == name) {
      h.fn(o, v);
    }
  }
}

void flow_string() {
  p('fixture.dart:83:6 flow_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  runString(hs, 'set', o, sourceString());
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:91:6 ctrl_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  runString(hs, 'clr', o, sourceString());
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
