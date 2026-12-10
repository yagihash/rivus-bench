import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield__await(int v) sync* {
  p('fixture.dart:11:15 giveflow_sync_star_yield__await');
  yield v;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__await() async {
  p('fixture.dart:28:14 flow_sync_star_yield__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__then(int v) sync* {
  p('fixture.dart:35:15 giveflow_sync_star_yield__then');
  yield v;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:40:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__then() async {
  p('fixture.dart:52:14 flow_sync_star_yield__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__listen(int v) sync* {
  p('fixture.dart:60:15 giveflow_sync_star_yield__listen');
  yield v;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__listen() async {
  p('fixture.dart:77:14 flow_sync_star_yield__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:82:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Iterable<int> giveflow_sync_star_yield__listen_async(int v) sync* {
  p('fixture.dart:94:15 giveflow_sync_star_yield__listen_async');
  yield v;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:99:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__listen_async() async {
  p('fixture.dart:111:14 flow_sync_star_yield__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:116:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Iterable<int> giveflow_sync_star_yield__awaitfor(int v) sync* {
  p('fixture.dart:128:15 giveflow_sync_star_yield__awaitfor');
  yield v;
}

Future<void> flow_sync_star_yield__awaitfor() async {
  p('fixture.dart:133:14 flow_sync_star_yield__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

Iterable<int> givectrl_1__await(int v) sync* {
  p('fixture.dart:151:15 givectrl_1__await');
  yield v;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:156:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__then(int v) sync* {
  p('fixture.dart:175:15 givectrl_1__then');
  yield v;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:180:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Iterable<int> givectrl_1__listen(int v) sync* {
  p('fixture.dart:200:15 givectrl_1__listen');
  yield v;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:205:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:217:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Iterable<int> givectrl_1__listen_async(int v) sync* {
  p('fixture.dart:234:15 givectrl_1__listen_async');
  yield v;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:239:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:251:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Iterable<int> givectrl_1__awaitfor(int v) sync* {
  p('fixture.dart:268:15 givectrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:273:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__await': flow_sync_star_yield__await, 'flow_sync_star_yield__then': flow_sync_star_yield__then, 'flow_sync_star_yield__listen': flow_sync_star_yield__listen, 'flow_sync_star_yield__listen_async': flow_sync_star_yield__listen_async, 'flow_sync_star_yield__awaitfor': flow_sync_star_yield__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
