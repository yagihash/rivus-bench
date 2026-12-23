import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--relay: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  sink(relay(() {
    p('fixture.dart:9:14 func-lit');
    final seen = held;
    return seen;
  }));
}

void ctrl_int() {
  p('fixture.dart:16:6 ctrl_int');
  final held = source();
  sink(relay(() {
    p('fixture.dart:19:14 func-lit');
    final seen = held;
    return 30;
  }));
}

void flow_string() {
  p('fixture.dart:26:6 flow_string');
  final held = sourceString();
  sinkString(relay(() {
    p('fixture.dart:29:20 func-lit');
    final seen = held;
    return seen;
  }));
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  final held = sourceString();
  sinkString(relay(() {
    p('fixture.dart:39:20 func-lit');
    final seen = held;
    return 'c30';
  }));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
