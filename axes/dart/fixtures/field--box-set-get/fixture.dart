import 'package:rivus_bench_rt/rt.dart';

// field--box-set-get: for each type a flow function and its control, which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final m = SlotInt<StInt>(StInt(20, 30));
  final m2 = SlotInt<StInt>(StInt(20, 30));
  m.n = StInt(source(), 20);
  m2.n = StInt(20, 30);
  sink(m.get().a);
}

void ctrl_int() {
  p('fixture.dart:30:6 ctrl_int');
  final m = SlotInt<StInt>(StInt(20, 30));
  final m2 = SlotInt<StInt>(StInt(20, 30));
  m.n = StInt(source(), 20);
  m2.n = StInt(20, 30);
  sink(m2.get().a);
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
    p('fixture.dart:49:5 SlotString.get');
    return n;
  }
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final m = SlotString<StString>(StString('c20', 'c30'));
  final m2 = SlotString<StString>(StString('c20', 'c30'));
  m.n = StString(sourceString(), 'c20');
  m2.n = StString('c20', 'c30');
  sinkString(m.get().a);
}

void ctrl_string() {
  p('fixture.dart:64:6 ctrl_string');
  final m = SlotString<StString>(StString('c20', 'c30'));
  final m2 = SlotString<StString>(StString('c20', 'c30'));
  m.n = StString(sourceString(), 'c20');
  m2.n = StString('c20', 'c30');
  sinkString(m2.get().a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
