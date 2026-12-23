import 'package:rivus_bench_rt/rt.dart';

// closure--write-self-arg: for each type a flow function and its control, which differs from it in one line.

void eachInt(int a, void Function(int) f) {
  p('fixture.dart:5:6 eachInt');
  f(a);
}

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);

  void run(int a) {
    p('fixture.dart:16:8 ObjInt.run');
    eachInt(a, (x) {
      p('fixture.dart:18:16 func-lit');
      s = x;
    });
  }
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  o.run(source());
  q.run(20);
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final o = ObjInt(20, 30);
  final q = ObjInt(20, 30);
  o.run(source());
  q.run(20);
  sink(q.s);
}

void eachString(String a, void Function(String) f) {
  p('fixture.dart:43:6 eachString');
  f(a);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);

  void run(String a) {
    p('fixture.dart:54:8 ObjString.run');
    eachString(a, (x) {
      p('fixture.dart:56:19 func-lit');
      s = x;
    });
  }
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  o.run(sourceString());
  q.run('c20');
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:72:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  final q = ObjString('c20', 'c30');
  o.run(sourceString());
  q.run('c20');
  sinkString(q.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
