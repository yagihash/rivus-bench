import 'package:rivus_bench_rt/rt.dart';

// late--cleanup: for each type a flow function and its control, which differs from it in one line.

class BoxInt {
  int a;
  BoxInt(this.a);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final o = BoxInt(20);
  final q = BoxInt(20);
  final register = (BoxInt b) {
    p('fixture.dart:14:20 func-lit');
    return () {
      p('fixture.dart:16:12 func-lit');
      sink(b.a);
    };
  };
  final cleanup = register(o);
  o.a = source();
  cleanup();
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final o = BoxInt(20);
  final q = BoxInt(20);
  final register = (BoxInt b) {
    p('fixture.dart:30:20 func-lit');
    return () {
      p('fixture.dart:32:12 func-lit');
      sink(b.a);
    };
  };
  final cleanup = register(o);
  q.a = source();
  cleanup();
}

class BoxString {
  String a;
  BoxString(this.a);
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final o = BoxString('c20');
  final q = BoxString('c20');
  final register = (BoxString b) {
    p('fixture.dart:51:20 func-lit');
    return () {
      p('fixture.dart:53:12 func-lit');
      sinkString(b.a);
    };
  };
  final cleanup = register(o);
  o.a = sourceString();
  cleanup();
}

void ctrl_string() {
  p('fixture.dart:63:6 ctrl_string');
  final o = BoxString('c20');
  final q = BoxString('c20');
  final register = (BoxString b) {
    p('fixture.dart:67:20 func-lit');
    return () {
      p('fixture.dart:69:12 func-lit');
      sinkString(b.a);
    };
  };
  final cleanup = register(o);
  q.a = sourceString();
  cleanup();
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
