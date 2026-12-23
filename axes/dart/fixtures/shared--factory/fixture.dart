import 'package:rivus_bench_rt/rt.dart';

// shared--factory: for each type a flow function and its control, which differs from it in one line.

class RegInt {
  int v;
  RegInt._(this.v);
  static final _one = RegInt._(20);
  factory RegInt() {
    p('fixture.dart:9:11 RegInt');
    return _one;
  }

  factory RegInt.fresh() {
    p('fixture.dart:14:18 RegInt.fresh');
    return RegInt._(30);
  }
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  RegInt().v = source();
  sink(RegInt().v);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  RegInt().v = source();
  sink(RegInt.fresh().v);
}

class RegString {
  String v;
  RegString._(this.v);
  static final _one = RegString._('c20');
  factory RegString() {
    p('fixture.dart:36:11 RegString');
    return _one;
  }

  factory RegString.fresh() {
    p('fixture.dart:41:21 RegString.fresh');
    return RegString._('c30');
  }
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  RegString().v = sourceString();
  sinkString(RegString().v);
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  RegString().v = sourceString();
  sinkString(RegString.fresh().v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
