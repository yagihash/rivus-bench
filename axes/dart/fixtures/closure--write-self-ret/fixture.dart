import 'package:rivus_bench_rt/rt.dart';

// closure--write-self-ret: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int s;
  int w;

  ObjInt(this.s, this.w);

  void Function(int) setter() {
    p('fixture.dart:11:22 ObjInt.setter');
    return (x) {
      p('fixture.dart:13:12 func-lit');
      s = x;
    };
  }

  void run(int a) {
    p('fixture.dart:19:8 ObjInt.run');
    final f = setter();
    f(a);
  }

  void keep(int a) {
    p('fixture.dart:25:8 ObjInt.keep');
    setter();
  }
}

void flow_int() {
  p('fixture.dart:31:6 flow_int');
  final o = ObjInt(20, 30);
  o.run(source());
  sink(o.s);
}

void ctrl_int() {
  p('fixture.dart:38:6 ctrl_int');
  final o = ObjInt(20, 30);
  o.keep(source());
  sink(o.s);
}

class ObjString {
  String s;
  String w;

  ObjString(this.s, this.w);

  void Function(String) setter() {
    p('fixture.dart:51:25 ObjString.setter');
    return (x) {
      p('fixture.dart:53:12 func-lit');
      s = x;
    };
  }

  void run(String a) {
    p('fixture.dart:59:8 ObjString.run');
    final f = setter();
    f(a);
  }

  void keep(String a) {
    p('fixture.dart:65:8 ObjString.keep');
    setter();
  }
}

void flow_string() {
  p('fixture.dart:71:6 flow_string');
  final o = ObjString('c20', 'c30');
  o.run(sourceString());
  sinkString(o.s);
}

void ctrl_string() {
  p('fixture.dart:78:6 ctrl_string');
  final o = ObjString('c20', 'c30');
  o.keep(sourceString());
  sinkString(o.s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
