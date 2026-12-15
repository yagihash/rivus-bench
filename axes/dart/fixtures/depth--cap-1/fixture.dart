import 'package:rivus_bench_rt/rt.dart';

// depth--cap-1: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:9:13 func-lit');
    return v;
  };
  sink(f());
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  final v = source();
  final k = 20;
  final f = () {
    p('fixture.dart:20:13 func-lit');
    return k;
  };
  sink(f());
}

void flow_string() {
  p('fixture.dart:27:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:31:13 func-lit');
    return v;
  };
  sinkString(f());
}

void ctrl_string() {
  p('fixture.dart:38:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final f = () {
    p('fixture.dart:42:13 func-lit');
    return k;
  };
  sinkString(f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
