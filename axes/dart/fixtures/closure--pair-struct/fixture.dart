import 'package:rivus_bench_rt/rt.dart';

// closure--pair-struct: for each type a flow function and its control, which differs from it in one line.

class PairInt {
  final void Function(int) set;
  final int Function() get;

  PairInt(this.set, this.get);
}

PairInt mkInt() {
  p('fixture.dart:12:9 mkInt');
  late int v;
  final set = (int x) {
    p('fixture.dart:15:15 func-lit');
    v = x;
  };
  final get = () {
    p('fixture.dart:19:15 func-lit');
    return v;
  };
  return PairInt(set, get);
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final a = mkInt();
  final b = mkInt();
  a.set(source());
  b.set(20);
  sink(a.get());
}

void ctrl_int() {
  p('fixture.dart:35:6 ctrl_int');
  final a = mkInt();
  final b = mkInt();
  a.set(source());
  b.set(20);
  sink(b.get());
}

class PairString {
  final void Function(String) set;
  final String Function() get;

  PairString(this.set, this.get);
}

PairString mkString() {
  p('fixture.dart:51:12 mkString');
  late String v;
  final set = (String x) {
    p('fixture.dart:54:15 func-lit');
    v = x;
  };
  final get = () {
    p('fixture.dart:58:15 func-lit');
    return v;
  };
  return PairString(set, get);
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final a = mkString();
  final b = mkString();
  a.set(sourceString());
  b.set('c20');
  sinkString(a.get());
}

void ctrl_string() {
  p('fixture.dart:74:6 ctrl_string');
  final a = mkString();
  final b = mkString();
  a.set(sourceString());
  b.set('c20');
  sinkString(b.get());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
