import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__await() async {
  p('fixture.dart:24:14 flow_do_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__then() async {
  p('fixture.dart:43:14 flow_do_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__listen() async {
  p('fixture.dart:63:14 flow_do_first__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:79:14 ctxListenAE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__listen_async() async {
  p('fixture.dart:92:14 flow_do_first__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_first__awaitfor() async {
  p('fixture.dart:108:14 flow_do_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      x = n == 0 ? ctxSrc : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:125:14 ctxAwaitI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__await() async {
  p('fixture.dart:138:14 flow_do_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:144:14 ctxThenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__then() async {
  p('fixture.dart:157:14 flow_do_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:164:14 ctxListenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__listen() async {
  p('fixture.dart:177:14 flow_do_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:193:14 ctxListenAI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__listen_async() async {
  p('fixture.dart:206:14 flow_do_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_cond__awaitfor() async {
  p('fixture.dart:222:14 flow_do_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      x = n == 0 ? 10 : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:252:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:258:14 ctxThenC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:271:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:278:14 ctxListenC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:291:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:296:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:307:14 ctxListenAC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:320:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:325:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:336:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      x = n == 0 ? 10 : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:353:14 ctxAwaitSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__await() async {
  p('fixture.dart:366:14 flow_do_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:372:14 ctxThenSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__then() async {
  p('fixture.dart:385:14 flow_do_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:392:14 ctxListenSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__listen() async {
  p('fixture.dart:405:14 flow_do_first_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:410:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:421:14 ctxListenASE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__listen_async() async {
  p('fixture.dart:434:14 flow_do_first_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:439:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_first_string__awaitfor() async {
  p('fixture.dart:450:14 flow_do_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      x = n == 0 ? ctxSrc : "c20";
      n++;
    } while (n < 2 && c >= 0 && d());
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:467:14 ctxAwaitSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:480:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:486:14 ctxThenSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:499:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:506:14 ctxListenSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:519:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:524:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:535:14 ctxListenASC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:548:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:553:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:564:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      x = n == 0 ? "c10" : "c20";
      n++;
    } while (n < 2 && c >= 0 && d());
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_do_first__await': flow_do_first__await, 'flow_do_first__then': flow_do_first__then, 'flow_do_first__listen': flow_do_first__listen, 'flow_do_first__listen_async': flow_do_first__listen_async, 'flow_do_first__awaitfor': flow_do_first__awaitfor, 'flow_do_cond__await': flow_do_cond__await, 'flow_do_cond__then': flow_do_cond__then, 'flow_do_cond__listen': flow_do_cond__listen, 'flow_do_cond__listen_async': flow_do_cond__listen_async, 'flow_do_cond__awaitfor': flow_do_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_do_first_string__await': flow_do_first_string__await, 'flow_do_first_string__then': flow_do_first_string__then, 'flow_do_first_string__listen': flow_do_first_string__listen, 'flow_do_first_string__listen_async': flow_do_first_string__listen_async, 'flow_do_first_string__awaitfor': flow_do_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
