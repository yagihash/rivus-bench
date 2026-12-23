import 'package:rivus_bench_rt/rt.dart';

// closure--write-self-field: for each type a flow function and its control, which differs from it in one line.

class HolderInt {
  void Function(int) f;

  HolderInt(this.f);
}

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);

  void run(int a) {
    p('fixture.dart:17:8 ObjInt.run');
    final h = HolderInt((x) {
      p('fixture.dart:19:25 func-lit');
      s = x;
    });
    h.f(a);
  }
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  o.run(source());
  q.run(20);
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  o.run(source());
  q.run(20);
  sink(q.s);
}

class HolderString {
  void Function(String) f;

  HolderString(this.f);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);

  void run(String a) {
    p('fixture.dart:57:8 ObjString.run');
    final h = HolderString((x) {
      p('fixture.dart:59:28 func-lit');
      s = x;
    });
    h.f(a);
  }
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  o.run(sourceString());
  q.run('c20');
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:76:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  o.run(sourceString());
  q.run('c20');
  sinkString(q.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
