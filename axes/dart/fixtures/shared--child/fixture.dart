import 'package:rivus_bench_rt/rt.dart';

// shared--child: for each type a flow function and its control, which differs from it in one line.

class LeafInt {
  int v;
  LeafInt(this.v);
}

class RegInt {
  final LeafInt l, r;
  RegInt(this.l, this.r);
  static RegInt? _one;
  static RegInt one() {
    p('fixture.dart:14:17 RegInt.one');
    return _one ??= RegInt(LeafInt(20), LeafInt(30));
  }

  LeafInt left() {
    p('fixture.dart:19:11 RegInt.left');
    return l;
  }

  LeafInt right() {
    p('fixture.dart:24:11 RegInt.right');
    return r;
  }
}

void flow_int() {
  p('fixture.dart:30:6 flow_int');
  RegInt.one().left().v = source();
  sink(RegInt.one().left().v);
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  RegInt.one().left().v = source();
  sink(RegInt.one().right().v);
}

class LeafString {
  String v;
  LeafString(this.v);
}

class RegString {
  final LeafString l, r;
  RegString(this.l, this.r);
  static RegString? _one;
  static RegString one() {
    p('fixture.dart:51:20 RegString.one');
    return _one ??= RegString(LeafString('c20'), LeafString('c30'));
  }

  LeafString left() {
    p('fixture.dart:56:14 RegString.left');
    return l;
  }

  LeafString right() {
    p('fixture.dart:61:14 RegString.right');
    return r;
  }
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  RegString.one().left().v = sourceString();
  sinkString(RegString.one().left().v);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  RegString.one().left().v = sourceString();
  sinkString(RegString.one().right().v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
