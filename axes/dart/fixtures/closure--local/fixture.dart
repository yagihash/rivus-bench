import 'package:rivus_bench_rt/rt.dart';

// closure--local: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final f = () {
    p('fixture.dart:7:13 func-lit');
    return source();
  };
  final g = () {
    p('fixture.dart:11:13 func-lit');
    return 20;
  };
  sink(f());
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final f = () {
    p('fixture.dart:20:13 func-lit');
    return source();
  };
  final g = () {
    p('fixture.dart:24:13 func-lit');
    return 20;
  };
  sink(g());
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  final f = () {
    p('fixture.dart:33:13 func-lit');
    return sourceString();
  };
  final g = () {
    p('fixture.dart:37:13 func-lit');
    return 'c20';
  };
  sinkString(f());
}

void ctrl_string() {
  p('fixture.dart:44:6 ctrl_string');
  final f = () {
    p('fixture.dart:46:13 func-lit');
    return sourceString();
  };
  final g = () {
    p('fixture.dart:50:13 func-lit');
    return 'c20';
  };
  sinkString(g());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
