import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__await(final int x, var int y) {
  this {
    p('fixture.dart:12:3 Pdflow_primary_arg_field__await');
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__await(a, -5).x;
  return r;
}

Future<void> flow_primary_arg_field__await() async {
  p('fixture.dart:25:14 flow_primary_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Pdflow_primary_arg_field__then(final int x, var int y) {
  this {
    p('fixture.dart:33:3 Pdflow_primary_arg_field__then');
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__then(a, -5).x;
  return r;
}

Future<void> flow_primary_arg_field__then() async {
  p('fixture.dart:46:14 flow_primary_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Pdflow_primary_arg_field__listen(final int x, var int y) {
  this {
    p('fixture.dart:55:3 Pdflow_primary_arg_field__listen');
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__listen(a, -5).x;
  return r;
}

Future<void> flow_primary_arg_field__listen() async {
  p('fixture.dart:68:14 flow_primary_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Pdflow_primary_arg_field__awaitfor(final int x, var int y) {
  this {
    p('fixture.dart:86:3 Pdflow_primary_arg_field__awaitfor');
  }
}

Future<void> flow_primary_arg_field__awaitfor() async {
  p('fixture.dart:91:14 flow_primary_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__awaitfor(a, -5).x;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Pdctrl_1__await(final int x, var int y) {
  this {
    p('fixture.dart:106:3 Pdctrl_1__await');
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:111:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__await(a, -5).x;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:119:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Pdctrl_1__then(final int x, var int y) {
  this {
    p('fixture.dart:127:3 Pdctrl_1__then');
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:132:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__then(a, -5).x;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:140:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Pdctrl_1__listen(final int x, var int y) {
  this {
    p('fixture.dart:149:3 Pdctrl_1__listen');
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__listen(a, -5).x;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:162:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:167:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Pdctrl_1__awaitfor(final int x, var int y) {
  this {
    p('fixture.dart:180:3 Pdctrl_1__awaitfor');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:185:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__awaitfor(a, -5).x;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__await': flow_primary_arg_field__await, 'flow_primary_arg_field__then': flow_primary_arg_field__then, 'flow_primary_arg_field__listen': flow_primary_arg_field__listen, 'flow_primary_arg_field__awaitfor': flow_primary_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
