import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__await() async {
  p('fixture.dart:20:14 flow_old_left__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__then() async {
  p('fixture.dart:35:14 flow_old_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__listen() async {
  p('fixture.dart:51:14 flow_old_left__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:56:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxListenAE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__listen_async() async {
  p('fixture.dart:76:14 flow_old_left__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:81:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_old_left__awaitfor() async {
  p('fixture.dart:92:14 flow_old_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    num x = ctxSrc;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:105:14 ctxAwaitC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:114:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:129:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxListenC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:145:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:150:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:161:14 ctxListenAC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:170:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:175:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:186:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    num x = 10;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_left__await': flow_old_left__await, 'flow_old_left__then': flow_old_left__then, 'flow_old_left__listen': flow_old_left__listen, 'flow_old_left__listen_async': flow_old_left__listen_async, 'flow_old_left__awaitfor': flow_old_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
