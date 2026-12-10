import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__await.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:14:3 Rnflow_named_primary_field__await.make');
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__await.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__await() async {
  p('fixture.dart:27:14 flow_named_primary_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Rnflow_named_primary_field__then.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:36:3 Rnflow_named_primary_field__then.make');
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__then.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__then() async {
  p('fixture.dart:49:14 flow_named_primary_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Rnflow_named_primary_field__listen.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:59:3 Rnflow_named_primary_field__listen.make');
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__listen.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__listen() async {
  p('fixture.dart:72:14 flow_named_primary_field__listen');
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

class Rnflow_named_primary_field__listen_async.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:91:3 Rnflow_named_primary_field__listen_async.make');
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:96:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__listen_async.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__listen_async() async {
  p('fixture.dart:104:14 flow_named_primary_field__listen_async');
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

class Rnflow_named_primary_field__awaitfor.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:123:3 Rnflow_named_primary_field__awaitfor.make');
  }
}

Future<void> flow_named_primary_field__awaitfor() async {
  p('fixture.dart:128:14 flow_named_primary_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__awaitfor.make(a).x;
    sink(r);
  }
}

class Rnctrl_1__await.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:143:3 Rnctrl_1__await.make');
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__await.make(a).x;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:156:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Rnctrl_1__then.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:165:3 Rnctrl_1__then.make');
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:170:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__then.make(a).x;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:178:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Rnctrl_1__listen.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:188:3 Rnctrl_1__listen.make');
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:193:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__listen.make(a).x;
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

class Rnctrl_1__listen_async.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:220:3 Rnctrl_1__listen_async.make');
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:225:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__listen_async.make(a).x;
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

class Rnctrl_1__awaitfor.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:252:3 Rnctrl_1__awaitfor.make');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:257:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__awaitfor.make(a).x;
    sink(r);
  }
}

class Rnflow_named_primary_field_string__await.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:272:3 Rnflow_named_primary_field_string__await.make');
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:277:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__await.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__await() async {
  p('fixture.dart:285:14 flow_named_primary_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Rnflow_named_primary_field_string__then.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:294:3 Rnflow_named_primary_field_string__then.make');
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__then.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__then() async {
  p('fixture.dart:307:14 flow_named_primary_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Rnflow_named_primary_field_string__listen.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:317:3 Rnflow_named_primary_field_string__listen.make');
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:322:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__listen.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__listen() async {
  p('fixture.dart:330:14 flow_named_primary_field_string__listen');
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

class Rnflow_named_primary_field_string__listen_async.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:349:3 Rnflow_named_primary_field_string__listen_async.make');
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:354:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__listen_async.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__listen_async() async {
  p('fixture.dart:362:14 flow_named_primary_field_string__listen_async');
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

class Rnflow_named_primary_field_string__awaitfor.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:381:3 Rnflow_named_primary_field_string__awaitfor.make');
  }
}

Future<void> flow_named_primary_field_string__awaitfor() async {
  p('fixture.dart:386:14 flow_named_primary_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Rnflow_named_primary_field_string__awaitfor.make(a).x;
    sinkString(r);
  }
}

class Rnctrl_2__await.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:401:3 Rnctrl_2__await.make');
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:406:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__await.make(a).x;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:414:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Rnctrl_2__then.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:423:3 Rnctrl_2__then.make');
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:428:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__then.make(a).x;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:436:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Rnctrl_2__listen.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:446:3 Rnctrl_2__listen.make');
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:451:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__listen.make(a).x;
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

class Rnctrl_2__listen_async.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:478:3 Rnctrl_2__listen_async.make');
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:483:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__listen_async.make(a).x;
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

class Rnctrl_2__awaitfor.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:510:3 Rnctrl_2__awaitfor.make');
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:515:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Rnctrl_2__awaitfor.make(a).x;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__await': flow_named_primary_field__await, 'flow_named_primary_field__then': flow_named_primary_field__then, 'flow_named_primary_field__listen': flow_named_primary_field__listen, 'flow_named_primary_field__listen_async': flow_named_primary_field__listen_async, 'flow_named_primary_field__awaitfor': flow_named_primary_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_named_primary_field_string__await': flow_named_primary_field_string__await, 'flow_named_primary_field_string__then': flow_named_primary_field_string__then, 'flow_named_primary_field_string__listen': flow_named_primary_field_string__listen, 'flow_named_primary_field_string__listen_async': flow_named_primary_field_string__listen_async, 'flow_named_primary_field_string__awaitfor': flow_named_primary_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
