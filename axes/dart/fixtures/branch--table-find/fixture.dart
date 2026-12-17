import 'package:rivus_bench_rt/rt.dart';

// branch--table-find: for each type a flow function and its control, which differs from it in one line.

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

void Function(HoldInt, int)? findInt(List<HdlInt> hs, String name) {
  p('fixture.dart:27:30 findInt');
  for (final h in hs) {
    if (h.name == name) {
      return h.fn;
    }
  }
  return null;
}

void flow_int() {
  p('fixture.dart:37:6 flow_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  final f = findInt(hs, 'set')!;
  f(o, source());
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:46:6 ctrl_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  final f = findInt(hs, 'clr')!;
  f(o, source());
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
  p('fixture.dart:67:6 setString');
  o.a = v;
}

void clrString(HoldString o, String v) {
  p('fixture.dart:72:6 clrString');
  o.a = 'c30';
}

void Function(HoldString, String)? findString(List<HdlString> hs, String name) {
  p('fixture.dart:77:36 findString');
  for (final h in hs) {
    if (h.name == name) {
      return h.fn;
    }
  }
  return null;
}

void flow_string() {
  p('fixture.dart:87:6 flow_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  final f = findString(hs, 'set')!;
  f(o, sourceString());
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:96:6 ctrl_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  final f = findString(hs, 'clr')!;
  f(o, sourceString());
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
