import 'package:rivus_bench_rt/rt.dart';

// bystander--stream-alone: for each type a flow function and its control, which differs from it in one line.

Future<void> flow_int() async {
  p('fixture.dart:5:14 flow_int');
  final s = Stream.fromIterable([source()]);
  final u = Stream.fromIterable([20]);
  sink(await s.first);
}

Future<void> ctrl_int() async {
  p('fixture.dart:12:14 ctrl_int');
  final s = Stream.fromIterable([source()]);
  final u = Stream.fromIterable([20]);
  sink(await u.first);
}

Future<void> flow_string() async {
  p('fixture.dart:19:14 flow_string');
  final s = Stream.fromIterable([sourceString()]);
  final u = Stream.fromIterable(['c20']);
  sinkString(await s.first);
}

Future<void> ctrl_string() async {
  p('fixture.dart:26:14 ctrl_string');
  final s = Stream.fromIterable([sourceString()]);
  final u = Stream.fromIterable(['c20']);
  sinkString(await u.first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
