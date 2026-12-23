import 'package:rb_hostdep/wrap.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--wrap: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  sink(wrapped(() => held)); // @p 21-25 fixture.dart:9:16 func-lit
}

void ctrl_int() {
  p('fixture.dart:12:6 ctrl_int');
  final held = source();
  sink(wrapped(() => 20)); // @p 21-23 fixture.dart:15:16 func-lit
}

void flow_string() {
  p('fixture.dart:18:6 flow_string');
  final held = sourceString();
  sinkString(wrapped(() => held)); // @p 27-31 fixture.dart:21:22 func-lit
}

void ctrl_string() {
  p('fixture.dart:24:6 ctrl_string');
  final held = sourceString();
  sinkString(wrapped(() => 'c20')); // @p 27-32 fixture.dart:27:22 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
