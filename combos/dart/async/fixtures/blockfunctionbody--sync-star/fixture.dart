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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__await() async {
  p('fixture.dart:28:14 flow_sync_star_yield__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Iterable<int> giveflow_sync_star_yield__then(int v) sync* {
  p('fixture.dart:34:15 giveflow_sync_star_yield__then');
  yield v;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__then() async {
  p('fixture.dart:51:14 flow_sync_star_yield__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Iterable<int> giveflow_sync_star_yield__listen(int v) sync* {
  p('fixture.dart:58:15 giveflow_sync_star_yield__listen');
  yield v;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__listen() async {
  p('fixture.dart:75:14 flow_sync_star_yield__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:80:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<int> giveflow_sync_star_yield__listen_async(int v) sync* {
  p('fixture.dart:91:15 giveflow_sync_star_yield__listen_async');
  yield v;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:96:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__listen_async() async {
  p('fixture.dart:108:14 flow_sync_star_yield__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:113:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<int> giveflow_sync_star_yield__awaitfor(int v) sync* {
  p('fixture.dart:124:15 giveflow_sync_star_yield__awaitfor');
  yield v;
}

Future<void> flow_sync_star_yield__awaitfor() async {
  p('fixture.dart:129:14 flow_sync_star_yield__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Iterable<int> givectrl_1__await(int v) sync* {
  p('fixture.dart:145:15 givectrl_1__await');
  yield v;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Iterable<int> givectrl_1__then(int v) sync* {
  p('fixture.dart:168:15 givectrl_1__then');
  yield v;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:173:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Iterable<int> givectrl_1__listen(int v) sync* {
  p('fixture.dart:192:15 givectrl_1__listen');
  yield v;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:197:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<int> givectrl_1__listen_async(int v) sync* {
  p('fixture.dart:225:15 givectrl_1__listen_async');
  yield v;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<int> givectrl_1__awaitfor(int v) sync* {
  p('fixture.dart:258:15 givectrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:263:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Iterable<String> giveflow_sync_star_yield_string__await(String v) sync* {
  p('fixture.dart:279:18 giveflow_sync_star_yield_string__await');
  yield v;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:284:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__await() async {
  p('fixture.dart:296:14 flow_sync_star_yield_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__then(String v) sync* {
  p('fixture.dart:302:18 giveflow_sync_star_yield_string__then');
  yield v;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:307:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__then() async {
  p('fixture.dart:319:14 flow_sync_star_yield_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Iterable<String> giveflow_sync_star_yield_string__listen(String v) sync* {
  p('fixture.dart:326:18 giveflow_sync_star_yield_string__listen');
  yield v;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:331:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__listen() async {
  p('fixture.dart:343:14 flow_sync_star_yield_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:348:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<String> giveflow_sync_star_yield_string__listen_async(String v) sync* {
  p('fixture.dart:359:18 giveflow_sync_star_yield_string__listen_async');
  yield v;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:364:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__listen_async() async {
  p('fixture.dart:376:14 flow_sync_star_yield_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:381:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<String> giveflow_sync_star_yield_string__awaitfor(String v) sync* {
  p('fixture.dart:392:18 giveflow_sync_star_yield_string__awaitfor');
  yield v;
}

Future<void> flow_sync_star_yield_string__awaitfor() async {
  p('fixture.dart:397:14 flow_sync_star_yield_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = giveflow_sync_star_yield_string__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Iterable<String> givectrl_2__await(String v) sync* {
  p('fixture.dart:413:18 givectrl_2__await');
  yield v;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:418:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__await(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:430:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Iterable<String> givectrl_2__then(String v) sync* {
  p('fixture.dart:436:18 givectrl_2__then');
  yield v;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:441:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__then(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:453:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Iterable<String> givectrl_2__listen(String v) sync* {
  p('fixture.dart:460:18 givectrl_2__listen');
  yield v;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:465:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__listen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:477:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:482:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<String> givectrl_2__listen_async(String v) sync* {
  p('fixture.dart:493:18 givectrl_2__listen_async');
  yield v;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:498:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__listen_async(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:510:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:515:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Iterable<String> givectrl_2__awaitfor(String v) sync* {
  p('fixture.dart:526:18 givectrl_2__awaitfor');
  yield v;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:531:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = givectrl_2__awaitfor(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__await': flow_sync_star_yield__await, 'flow_sync_star_yield__then': flow_sync_star_yield__then, 'flow_sync_star_yield__listen': flow_sync_star_yield__listen, 'flow_sync_star_yield__listen_async': flow_sync_star_yield__listen_async, 'flow_sync_star_yield__awaitfor': flow_sync_star_yield__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_sync_star_yield_string__await': flow_sync_star_yield_string__await, 'flow_sync_star_yield_string__then': flow_sync_star_yield_string__then, 'flow_sync_star_yield_string__listen': flow_sync_star_yield_string__listen, 'flow_sync_star_yield_string__listen_async': flow_sync_star_yield_string__listen_async, 'flow_sync_star_yield_string__awaitfor': flow_sync_star_yield_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
