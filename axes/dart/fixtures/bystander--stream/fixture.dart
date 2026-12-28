import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// bystander--stream: for each type a flow function and its control, which differs from it in one line.

class IdleInt extends Stream<int> {
  @override
  StreamSubscription<int> listen(void Function(int)? onData, {Function? onError, void Function()? onDone, bool? cancelOnError}) {
    p('fixture.dart:8:27 IdleInt.listen');
    return Stream<int>.empty().listen(onData, onError: onError, onDone: onDone, cancelOnError: cancelOnError);
  }
}

Future<void> flow_int() async {
  p('fixture.dart:14:14 flow_int');
  final s = Stream.fromIterable([source()]);
  final u = Stream.fromIterable([20]);
  sink(await s.first);
}

Future<void> ctrl_int() async {
  p('fixture.dart:21:14 ctrl_int');
  final s = Stream.fromIterable([source()]);
  final u = Stream.fromIterable([20]);
  sink(await u.first);
}

class IdleString extends Stream<String> {
  @override
  StreamSubscription<String> listen(void Function(String)? onData, {Function? onError, void Function()? onDone, bool? cancelOnError}) {
    p('fixture.dart:30:30 IdleString.listen');
    return Stream<String>.empty().listen(onData, onError: onError, onDone: onDone, cancelOnError: cancelOnError);
  }
}

Future<void> flow_string() async {
  p('fixture.dart:36:14 flow_string');
  final s = Stream.fromIterable([sourceString()]);
  final u = Stream.fromIterable(['c20']);
  sinkString(await s.first);
}

Future<void> ctrl_string() async {
  p('fixture.dart:43:14 ctrl_string');
  final s = Stream.fromIterable([sourceString()]);
  final u = Stream.fromIterable(['c20']);
  sinkString(await u.first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
