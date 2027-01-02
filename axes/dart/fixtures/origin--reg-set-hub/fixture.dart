import 'package:rivus_bench_rt/rt.dart';

// origin--reg-set-hub: for each type a flow function and two controls, each of which differs from it in one line.

class ObjInt {
  int a;
  ObjInt(this.a);
}

class HubInt {
  final xs = <ObjInt>{};

  void register(ObjInt x) {
    p('fixture.dart:13:8 HubInt.register');
    xs.add(x);
  }

  void all(int v) {
    p('fixture.dart:18:8 HubInt.all');
    for (final x in xs) {
      x.a = v;
    }
  }
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final h = HubInt();
  h.register(o);
  h.all(s);
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:38:6 ctrl_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final h = HubInt();
  h.register(o);
  h.all(s);
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:50:6 ctrl2_int');
  final o = ObjInt(30);
  final o2 = ObjInt(30);
  final s = source();
  final k = 20;
  final h = HubInt();
  h.register(o);
  h.all(k);
  sink(o.a);
}

class ObjString {
  String a;
  ObjString(this.a);
}

class HubString {
  final xs = <ObjString>{};

  void register(ObjString x) {
    p('fixture.dart:70:8 HubString.register');
    xs.add(x);
  }

  void all(String v) {
    p('fixture.dart:75:8 HubString.all');
    for (final x in xs) {
      x.a = v;
    }
  }
}

void flow_string() {
  p('fixture.dart:83:6 flow_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final h = HubString();
  h.register(o);
  h.all(s);
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:95:6 ctrl_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final h = HubString();
  h.register(o);
  h.all(s);
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:107:6 ctrl2_string');
  final o = ObjString('c30');
  final o2 = ObjString('c30');
  final s = sourceString();
  final k = 'c20';
  final h = HubString();
  h.register(o);
  h.all(k);
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
