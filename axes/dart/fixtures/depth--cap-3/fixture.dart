import 'package:rivus_bench_rt/rt.dart';

// depth--cap-3: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:9:13 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:13:13 func-lit');
    return f();
  };
  late int Function(int) h;
  h = (int n) {
    p('fixture.dart:18:7 func-lit');
    if (n == 0) {
      return g();
    }
    return h(n - 1);
  };
  sink(h(1));
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:32:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:36:13 func-lit');
    return f();
  };
  late int Function(int) h;
  h = (int n) {
    p('fixture.dart:41:7 func-lit');
    if (n == 0) {
      return g();
    }
    return h(n - 1);
  };
  sink(h(1));
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:55:13 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:59:13 func-lit');
    return f();
  };
  late String Function(int) h;
  h = (int n) {
    p('fixture.dart:64:7 func-lit');
    if (n == 0) {
      return g();
    }
    return h(n - 1);
  };
  sinkString(h(1));
}

void ctrl_string() {
  p('fixture.dart:74:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:78:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:82:13 func-lit');
    return f();
  };
  late String Function(int) h;
  h = (int n) {
    p('fixture.dart:87:7 func-lit');
    if (n == 0) {
      return g();
    }
    return h(n - 1);
  };
  sinkString(h(1));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
