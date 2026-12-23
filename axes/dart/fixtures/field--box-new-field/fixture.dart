import 'package:rivus_bench_rt/rt.dart';

// field--box-new-field: for each type a flow function and its control, which differs from it in one line.

class StInt {
  int a;
  int b;
  StInt(this.a, this.b);
}

class SlotInt<T> {
  T n;
  SlotInt(this.n);
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final m = SlotInt<StInt>(StInt(source(), 20));
  sink(m.n.a);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final m = SlotInt<StInt>(StInt(source(), 20));
  sink(m.n.b);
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

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final m = SlotString<StString>(StString(sourceString(), 'c20'));
  sinkString(m.n.a);
}

void ctrl_string() {
  p('fixture.dart:45:6 ctrl_string');
  final m = SlotString<StString>(StString(sourceString(), 'c20'));
  sinkString(m.n.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
