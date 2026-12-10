import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__await(int v) async* {
  p('fixture.dart:11:13 giveflow_async_star_yield__await');
  yield v;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__await(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__await() async {
  p('fixture.dart:27:14 flow_async_star_yield__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Stream<int> giveflow_async_star_yield__then(int v) async* {
  p('fixture.dart:33:13 giveflow_async_star_yield__then');
  yield v;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__then(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__then() async {
  p('fixture.dart:49:14 flow_async_star_yield__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Stream<int> giveflow_async_star_yield__listen(int v) async* {
  p('fixture.dart:56:13 giveflow_async_star_yield__listen');
  yield v;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__listen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__listen() async {
  p('fixture.dart:72:14 flow_async_star_yield__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> giveflow_async_star_yield__listen_async(int v) async* {
  p('fixture.dart:88:13 giveflow_async_star_yield__listen_async');
  yield v;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:93:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__listen_async(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__listen_async() async {
  p('fixture.dart:104:14 flow_async_star_yield__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:109:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> giveflow_async_star_yield__awaitfor(int v) async* {
  p('fixture.dart:120:13 giveflow_async_star_yield__awaitfor');
  yield v;
}

Future<void> flow_async_star_yield__awaitfor() async {
  p('fixture.dart:125:14 flow_async_star_yield__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__awaitfor(a)) {
      r = x;
    }
    sink(r);
  }
}

Stream<int> givectrl_1__await(int v) async* {
  p('fixture.dart:140:13 givectrl_1__await');
  yield v;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:145:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__await(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:156:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Stream<int> givectrl_1__then(int v) async* {
  p('fixture.dart:162:13 givectrl_1__then');
  yield v;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__then(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:178:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Stream<int> givectrl_1__listen(int v) async* {
  p('fixture.dart:185:13 givectrl_1__listen');
  yield v;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:190:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__listen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:201:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:206:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> givectrl_1__listen_async(int v) async* {
  p('fixture.dart:217:13 givectrl_1__listen_async');
  yield v;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:222:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__listen_async(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:233:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> givectrl_1__awaitfor(int v) async* {
  p('fixture.dart:249:13 givectrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:254:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__awaitfor(a)) {
      r = x;
    }
    sink(r);
  }
}

Stream<String> giveflow_async_star_yield_string__await(String v) async* {
  p('fixture.dart:269:16 giveflow_async_star_yield_string__await');
  yield v;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:274:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__await(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__await() async {
  p('fixture.dart:285:14 flow_async_star_yield_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Stream<String> giveflow_async_star_yield_string__then(String v) async* {
  p('fixture.dart:291:16 giveflow_async_star_yield_string__then');
  yield v;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:296:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__then(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__then() async {
  p('fixture.dart:307:14 flow_async_star_yield_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Stream<String> giveflow_async_star_yield_string__listen(String v) async* {
  p('fixture.dart:314:16 giveflow_async_star_yield_string__listen');
  yield v;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:319:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__listen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__listen() async {
  p('fixture.dart:330:14 flow_async_star_yield_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:335:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> giveflow_async_star_yield_string__listen_async(String v) async* {
  p('fixture.dart:346:16 giveflow_async_star_yield_string__listen_async');
  yield v;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:351:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__listen_async(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__listen_async() async {
  p('fixture.dart:362:14 flow_async_star_yield_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:367:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> giveflow_async_star_yield_string__awaitfor(String v) async* {
  p('fixture.dart:378:16 giveflow_async_star_yield_string__awaitfor');
  yield v;
}

Future<void> flow_async_star_yield_string__awaitfor() async {
  p('fixture.dart:383:14 flow_async_star_yield_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in giveflow_async_star_yield_string__awaitfor(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Stream<String> givectrl_2__await(String v) async* {
  p('fixture.dart:398:16 givectrl_2__await');
  yield v;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:403:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__await(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:414:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Stream<String> givectrl_2__then(String v) async* {
  p('fixture.dart:420:16 givectrl_2__then');
  yield v;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:425:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__then(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:436:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Stream<String> givectrl_2__listen(String v) async* {
  p('fixture.dart:443:16 givectrl_2__listen');
  yield v;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:448:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__listen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:459:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:464:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> givectrl_2__listen_async(String v) async* {
  p('fixture.dart:475:16 givectrl_2__listen_async');
  yield v;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:480:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__listen_async(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:491:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:496:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> givectrl_2__awaitfor(String v) async* {
  p('fixture.dart:507:16 givectrl_2__awaitfor');
  yield v;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:512:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in givectrl_2__awaitfor(a)) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__await': flow_async_star_yield__await, 'flow_async_star_yield__then': flow_async_star_yield__then, 'flow_async_star_yield__listen': flow_async_star_yield__listen, 'flow_async_star_yield__listen_async': flow_async_star_yield__listen_async, 'flow_async_star_yield__awaitfor': flow_async_star_yield__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_async_star_yield_string__await': flow_async_star_yield_string__await, 'flow_async_star_yield_string__then': flow_async_star_yield_string__then, 'flow_async_star_yield_string__listen': flow_async_star_yield_string__listen, 'flow_async_star_yield_string__listen_async': flow_async_star_yield_string__listen_async, 'flow_async_star_yield_string__awaitfor': flow_async_star_yield_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
