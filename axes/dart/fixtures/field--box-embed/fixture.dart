import 'package:rivus_bench_rt/rt.dart';

// field--box-embed: for each type a flow function and its control, which differs from it in one line.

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

class OuterInt extends SlotInt<StInt> {
  OuterInt(super.n);
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final o = OuterInt(StInt(source(), 20));
  final o2 = OuterInt(StInt(20, 30));
  sink(o.get().a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final o = OuterInt(StInt(source(), 20));
  final o2 = OuterInt(StInt(20, 30));
  sink(o2.get().a);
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

class OuterString extends SlotString<StString> {
  OuterString(super.n);
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final o = OuterString(StString(sourceString(), 'c20'));
  final o2 = OuterString(StString('c20', 'c30'));
  sinkString(o.get().a);
}

void ctrl_string() {
  p('fixture.dart:66:6 ctrl_string');
  final o = OuterString(StString(sourceString(), 'c20'));
  final o2 = OuterString(StString('c20', 'c30'));
  sinkString(o2.get().a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
