import 'package:rivus_bench_rt/rt.dart';

// closure--write-self-list: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);

  void run(int a) {
    p('fixture.dart:11:8 ObjInt.run');
    final fs = <void Function(int)>[(x) {
      p('fixture.dart:13:37 func-lit');
      s = x;
    }];
    fs[0](a);
  }
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final o = ObjInt(20, 30);
  o.run(source());
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final o = ObjInt(20, 30);
  o.run(source());
  sink(o.w);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);

  void run(String a) {
    p('fixture.dart:41:8 ObjString.run');
    final fs = <void Function(String)>[(x) {
      p('fixture.dart:43:40 func-lit');
      s = x;
    }];
    fs[0](a);
  }
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final o = ObjString('c20', 'c30');
  o.run(sourceString());
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:58:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  o.run(sourceString());
  sinkString(o.w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
