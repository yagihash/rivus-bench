import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// late--task: for each type a flow function and its control, which differs from it in one line.

Future<void> flow_int() async {
  p('fixture.dart:6:14 flow_int');
  var s = 20;
  var y = 20;
  final gate = Completer<void>();
  final done = () async {
    p('fixture.dart:11:16 func-lit');
    await gate.future;
    sink(s);
  }();
  s = source();
  gate.complete();
  await done;
}

Future<void> ctrl_int() async {
  p('fixture.dart:21:14 ctrl_int');
  var s = 20;
  var y = 20;
  final gate = Completer<void>();
  final done = () async {
    p('fixture.dart:26:16 func-lit');
    await gate.future;
    sink(s);
  }();
  y = source();
  gate.complete();
  await done;
}

Future<void> flow_string() async {
  p('fixture.dart:36:14 flow_string');
  var s = 'c20';
  var y = 'c20';
  final gate = Completer<void>();
  final done = () async {
    p('fixture.dart:41:16 func-lit');
    await gate.future;
    sinkString(s);
  }();
  s = sourceString();
  gate.complete();
  await done;
}

Future<void> ctrl_string() async {
  p('fixture.dart:51:14 ctrl_string');
  var s = 'c20';
  var y = 'c20';
  final gate = Completer<void>();
  final done = () async {
    p('fixture.dart:56:16 func-lit');
    await gate.future;
    sinkString(s);
  }();
  y = sourceString();
  gate.complete();
  await done;
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
