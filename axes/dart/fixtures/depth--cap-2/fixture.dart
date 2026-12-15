import 'package:rivus_bench_rt/rt.dart';

// depth--cap-2: for each type a flow function and its control, which differs from it in one line.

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
  sink(g());
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:24:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:28:13 func-lit');
    return f();
  };
  sink(g());
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:39:13 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:43:13 func-lit');
    return f();
  };
  sinkString(g());
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:54:13 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:58:13 func-lit');
    return f();
  };
  sinkString(g());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
