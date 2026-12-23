import 'package:rivus_bench_rt/rt.dart';

// field--box-wrap-field: for each type a flow function and its control, which differs from it in one line.

class StInt {
  int a;
  int b;
  StInt(this.a, this.b);
}

class SlotInt<T> {
  T n;
  SlotInt(this.n);
}

SlotInt<T> wrapInt<T>(T s) {
  p('fixture.dart:16:12 wrapInt');
  return SlotInt<T>(s);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final m = wrapInt(StInt(source(), 20));
  final m2 = wrapInt(StInt(20, 30));
  sink(m.n.a);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final m = wrapInt(StInt(source(), 20));
  final m2 = wrapInt(StInt(20, 30));
  sink(m2.n.a);
}

class StString {
  String a;
  String b;
  StString(this.a, this.b);
}

class SlotString<T> {
  T n;
  SlotString(this.n);
}

SlotString<T> wrapString<T>(T s) {
  p('fixture.dart:46:15 wrapString');
  return SlotString<T>(s);
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final m = wrapString(StString(sourceString(), 'c20'));
  final m2 = wrapString(StString('c20', 'c30'));
  sinkString(m.n.a);
}

void ctrl_string() {
  p('fixture.dart:58:6 ctrl_string');
  final m = wrapString(StString(sourceString(), 'c20'));
  final m2 = wrapString(StString('c20', 'c30'));
  sinkString(m2.n.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
