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
  var n = 1;
  late int Function() h;
  h = () {
    p('fixture.dart:19:7 func-lit');
    if (n == 0) {
      return g();
    }
    n--;
    return h();
  };
  sink(h());
}

void ctrl_int() {
  p('fixture.dart:30:6 ctrl_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:34:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:38:13 func-lit');
    return f();
  };
  var n = 1;
  late int Function() h;
  h = () {
    p('fixture.dart:44:7 func-lit');
    if (n == 0) {
      return g();
    }
    n--;
    return h();
  };
  sink(h());
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:59:13 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:63:13 func-lit');
    return f();
  };
  var n = 1;
  late String Function() h;
  h = () {
    p('fixture.dart:69:7 func-lit');
    if (n == 0) {
      return g();
    }
    n--;
    return h();
  };
  sinkString(h());
}

void ctrl_string() {
  p('fixture.dart:80:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:84:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:88:13 func-lit');
    return f();
  };
  var n = 1;
  late String Function() h;
  h = () {
    p('fixture.dart:94:7 func-lit');
    if (n == 0) {
      return g();
    }
    n--;
    return h();
  };
  sinkString(h());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
