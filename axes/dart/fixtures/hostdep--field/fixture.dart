import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--field: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  final other = 20;
  final kept = Keeper(() => held); // @p 28-32 fixture.dart:10:23 func-lit
  sink(kept.fire());
}

void ctrl_int() {
  p('fixture.dart:14:6 ctrl_int');
  final held = source();
  final other = 20;
  final kept = Keeper(() => other); // @p 28-33 fixture.dart:18:23 func-lit
  sink(kept.fire());
}

void flow_string() {
  p('fixture.dart:22:6 flow_string');
  final held = sourceString();
  final other = 'c20';
  final kept = Keeper(() => held); // @p 28-32 fixture.dart:26:23 func-lit
  sinkString(kept.fire());
}

void ctrl_string() {
  p('fixture.dart:30:6 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  final kept = Keeper(() => other); // @p 28-33 fixture.dart:34:23 func-lit
  sinkString(kept.fire());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
