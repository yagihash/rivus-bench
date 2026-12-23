import 'package:rivus_bench_rt/rt.dart';

// shared--getter: for each type a flow function and its control, which differs from it in one line.

class RegInt {
  int v;
  RegInt(this.v);
  static final _one = RegInt(20);
  static final _two = RegInt(30);
  static RegInt get one {
    p('fixture.dart:10:21 RegInt.one');
    return _one;
  }

  static RegInt get two {
    p('fixture.dart:15:21 RegInt.two');
    return _two;
  }
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  RegInt.one.v = source();
  sink(RegInt.one.v);
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  RegInt.one.v = source();
  sink(RegInt.two.v);
}

class RegString {
  String v;
  RegString(this.v);
  static final _one = RegString('c20');
  static final _two = RegString('c30');
  static RegString get one {
    p('fixture.dart:38:24 RegString.one');
    return _one;
  }

  static RegString get two {
    p('fixture.dart:43:24 RegString.two');
    return _two;
  }
}

void flow_string() {
  p('fixture.dart:49:6 flow_string');
  RegString.one.v = sourceString();
  sinkString(RegString.one.v);
}

void ctrl_string() {
  p('fixture.dart:55:6 ctrl_string');
  RegString.one.v = sourceString();
  sinkString(RegString.two.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
