import 'package:rb_hostdep/wrap.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--wrap-twice: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  sink(wrappedTwice(() => held)); // @p 26-30 fixture.dart:9:21 func-lit
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final held = source();
  sink(wrappedTwice(() => 20)); // @p 26-28 fixture.dart:15:21 func-lit
}

void flow_string() {
  p('fixture.dart:18:6 flow_string');
  final held = sourceString();
  sinkString(wrappedTwice(() => held)); // @p 32-36 fixture.dart:21:27 func-lit
}

void ctrl_string() {
  p('fixture.dart:24:6 ctrl_string');
  final held = sourceString();
  sinkString(wrappedTwice(() => 'c20')); // @p 32-37 fixture.dart:27:27 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
