import 'package:rivus_bench_rt/rt.dart';

// field--box-wrap-get: for each type a flow function and its control, which differs from it in one line.

class StInt {
  int a;
  int b;
  StInt(this.a, this.b);
}

class SlotInt<T> {
  T n;
  SlotInt(this.n);

  T get() {
    p('fixture.dart:15:5 SlotInt.get');
    return n;
  }
}

SlotInt<T> wrapInt<T>(T s) {
  p('fixture.dart:21:12 wrapInt');
  return SlotInt<T>(s);
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final m = wrapInt(StInt(source(), 20));
  sink(m.get().a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final m = wrapInt(StInt(source(), 20));
  sink(m.get().b);
}

class StString {
  String a;
  String b;
  StString(this.a, this.b);
}

class SlotString<T> {
  T n;
  SlotString(this.n);

  T get() {
    p('fixture.dart:48:5 SlotString.get');
    return n;
  }
}

SlotString<T> wrapString<T>(T s) {
  p('fixture.dart:54:15 wrapString');
  return SlotString<T>(s);
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final m = wrapString(StString(sourceString(), 'c20'));
  sinkString(m.get().a);
}

void ctrl_string() {
  p('fixture.dart:65:6 ctrl_string');
  final m = wrapString(StString(sourceString(), 'c20'));
  sinkString(m.get().b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
