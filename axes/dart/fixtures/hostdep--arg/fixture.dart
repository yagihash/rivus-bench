import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--arg: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  final other = 20;
  sink(startSpan((span) => held)); // @p 27-31 fixture.dart:10:18 func-lit
}

void ctrl_int() {
  p('fixture.dart:13:6 ctrl_int');
  final held = source();
  final other = 20;
  sink(startSpan((span) => other)); // @p 27-32 fixture.dart:17:18 func-lit
}

void flow_string() {
  p('fixture.dart:20:6 flow_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(startSpan((span) => held)); // @p 33-37 fixture.dart:24:24 func-lit
}

void ctrl_string() {
  p('fixture.dart:27:6 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(startSpan((span) => other)); // @p 33-38 fixture.dart:31:24 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
