import 'package:rivus_bench_rt/rt.dart';

// branch--table-scan: for each type a flow function and its control, which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  for (final h in hs) {
    if (h.name == 'set') {
      h.fn(o, source());
    }
  }
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:39:6 ctrl_int');
  final o = HoldInt(20, 20);
  final hs = [HdlInt('set', setInt), HdlInt('clr', clrInt)];
  for (final h in hs) {
    if (h.name == 'clr') {
      h.fn(o, source());
    }
  }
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
  p('fixture.dart:63:6 setString');
  o.a = v;
}

void clrString(HoldString o, String v) {
  p('fixture.dart:68:6 clrString');
  o.a = 'c30';
}

void flow_string() {
  p('fixture.dart:73:6 flow_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  for (final h in hs) {
    if (h.name == 'set') {
      h.fn(o, sourceString());
    }
  }
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:85:6 ctrl_string');
  final o = HoldString('c20', 'c20');
  final hs = [HdlString('set', setString), HdlString('clr', clrString)];
  for (final h in hs) {
    if (h.name == 'clr') {
      h.fn(o, sourceString());
    }
  }
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
