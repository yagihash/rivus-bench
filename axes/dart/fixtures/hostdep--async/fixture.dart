import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// hostdep--async: for each type a flow function and its control, which differs from it in one line.

Future<void> flow_int() async {
  p('fixture.dart:6:14 flow_int');
  final held = source();
  final other = 20;
  sink(await later(() async => held)); // @p 31-35 fixture.dart:10:20 func-lit
}

Future<void> ctrl_int() async {
  p('fixture.dart:13:14 ctrl_int');
  final held = source();
  final other = 20;
  sink(await later(() async => other)); // @p 31-36 fixture.dart:17:20 func-lit
}

Future<void> flow_string() async {
  p('fixture.dart:20:14 flow_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(await later(() async => held)); // @p 37-41 fixture.dart:24:26 func-lit
}

Future<void> ctrl_string() async {
  p('fixture.dart:27:14 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  sinkString(await later(() async => other)); // @p 37-42 fixture.dart:31:26 func-lit
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
