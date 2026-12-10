import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

Future<void> flow_for3_body__await() async {
  p('fixture.dart:22:14 flow_for3_body__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:28:14 ctxThenE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

Future<void> flow_for3_body__then() async {
  p('fixture.dart:39:14 flow_for3_body__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

Future<void> flow_for3_body__listen() async {
  p('fixture.dart:57:14 flow_for3_body__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:62:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxListenAE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

Future<void> flow_for3_body__listen_async() async {
  p('fixture.dart:84:14 flow_for3_body__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:89:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for3_body__awaitfor() async {
  p('fixture.dart:100:14 flow_for3_body__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:115:14 ctxAwaitI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> flow_for3_cond__await() async {
  p('fixture.dart:126:14 flow_for3_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:132:14 ctxThenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> flow_for3_cond__then() async {
  p('fixture.dart:143:14 flow_for3_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:150:14 ctxListenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> flow_for3_cond__listen() async {
  p('fixture.dart:161:14 flow_for3_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:177:14 ctxListenAI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> flow_for3_cond__listen_async() async {
  p('fixture.dart:188:14 flow_for3_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:193:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for3_cond__awaitfor() async {
  p('fixture.dart:204:14 flow_for3_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:219:14 ctxAwaitC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:230:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:236:14 ctxThenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:247:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:254:14 ctxListenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:265:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:270:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:281:14 ctxListenAC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:292:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:297:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:308:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:323:14 ctxAwaitSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

Future<void> flow_for3_body_string__await() async {
  p('fixture.dart:334:14 flow_for3_body_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:340:14 ctxThenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

Future<void> flow_for3_body_string__then() async {
  p('fixture.dart:351:14 flow_for3_body_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:358:14 ctxListenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

Future<void> flow_for3_body_string__listen() async {
  p('fixture.dart:369:14 flow_for3_body_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:374:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenASE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

Future<void> flow_for3_body_string__listen_async() async {
  p('fixture.dart:396:14 flow_for3_body_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:401:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for3_body_string__awaitfor() async {
  p('fixture.dart:412:14 flow_for3_body_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = "c40";
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:427:14 ctxAwaitSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:438:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:444:14 ctxThenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:455:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:462:14 ctxListenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:473:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:478:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:489:14 ctxListenASC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:500:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:505:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:516:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = "c20";
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_for3_body__await': flow_for3_body__await, 'flow_for3_body__then': flow_for3_body__then, 'flow_for3_body__listen': flow_for3_body__listen, 'flow_for3_body__listen_async': flow_for3_body__listen_async, 'flow_for3_body__awaitfor': flow_for3_body__awaitfor, 'flow_for3_cond__await': flow_for3_cond__await, 'flow_for3_cond__then': flow_for3_cond__then, 'flow_for3_cond__listen': flow_for3_cond__listen, 'flow_for3_cond__listen_async': flow_for3_cond__listen_async, 'flow_for3_cond__awaitfor': flow_for3_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_for3_body_string__await': flow_for3_body_string__await, 'flow_for3_body_string__then': flow_for3_body_string__then, 'flow_for3_body_string__listen': flow_for3_body_string__listen, 'flow_for3_body_string__listen_async': flow_for3_body_string__listen_async, 'flow_for3_body_string__awaitfor': flow_for3_body_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
