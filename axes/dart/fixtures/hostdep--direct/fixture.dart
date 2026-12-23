import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--direct: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  final other = 20;
  sink(run(() => held)); // @p 17-21 fixture.dart:10:12 func-lit
}

void ctrl_int() {
  p('fixture.dart:13:6 ctrl_int');
  final held = source();
  final other = 20;
  sink(run(() => other)); // @p 17-22 fixture.dart:17:12 func-lit
}

void flow_string() {
  p('fixture.dart:20:6 flow_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(run(() => held)); // @p 23-27 fixture.dart:24:18 func-lit
}

void ctrl_string() {
  p('fixture.dart:27:6 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(run(() => other)); // @p 23-28 fixture.dart:31:18 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
