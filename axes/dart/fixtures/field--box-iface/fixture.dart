import 'package:rivus_bench_rt/rt.dart';

// field--box-iface: for each type a flow function and its control, which differs from it in one line.

class StInt {
  int a;
  int b;
  StInt(this.a, this.b);
}

abstract interface class GetterInt<T> {
  T get();
}

class SlotInt<T> implements GetterInt<T> {
  T n;
  SlotInt(this.n);

  T get() {
    p('fixture.dart:19:5 SlotInt.get');
    return n;
  }
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final GetterInt<StInt> g = SlotInt<StInt>(StInt(source(), 20));
  final GetterInt<StInt> g2 = SlotInt<StInt>(StInt(20, 30));
  sink(g.get().a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final GetterInt<StInt> g = SlotInt<StInt>(StInt(source(), 20));
  final GetterInt<StInt> g2 = SlotInt<StInt>(StInt(20, 30));
  sink(g2.get().a);
}

class StString {
  String a;
  String b;
  StString(this.a, this.b);
}

abstract interface class GetterString<T> {
  T get();
}

class SlotString<T> implements GetterString<T> {
  T n;
  SlotString(this.n);

  T get() {
    p('fixture.dart:53:5 SlotString.get');
    return n;
  }
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final GetterString<StString> g = SlotString<StString>(StString(sourceString(), 'c20'));
  final GetterString<StString> g2 = SlotString<StString>(StString('c20', 'c30'));
  sinkString(g.get().a);
}

void ctrl_string() {
  p('fixture.dart:66:6 ctrl_string');
  final GetterString<StString> g = SlotString<StString>(StString(sourceString(), 'c20'));
  final GetterString<StString> g2 = SlotString<StString>(StString('c20', 'c30'));
  sinkString(g2.get().a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
