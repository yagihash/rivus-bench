import 'package:rivus_bench_rt/rt.dart';

// late--local-fn: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  var s = 20;
  var y = 20;
  final f = () {
    p('fixture.dart:9:13 func-lit');
    sink(s);
  };
  s = source();
  f();
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  var s = 20;
  var y = 20;
  final f = () {
    p('fixture.dart:21:13 func-lit');
    sink(s);
  };
  y = source();
  f();
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  var s = 'c20';
  var y = 'c20';
  final f = () {
    p('fixture.dart:33:13 func-lit');
    sinkString(s);
  };
  s = sourceString();
  f();
}

void ctrl_string() {
  p('fixture.dart:41:6 ctrl_string');
  var s = 'c20';
  var y = 'c20';
  final f = () {
    p('fixture.dart:45:13 func-lit');
    sinkString(s);
  };
  y = sourceString();
  f();
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
