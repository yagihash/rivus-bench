import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__await {
  final int n;
  Dshflow_static_call__await(this.n);
  static Dshflow_static_call__await make(int n) {
    p('fixture.dart:14:37 Dshflow_static_call__await.make');
    final r = Dshflow_static_call__await(n);
    return r;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__await b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__await() async {
  p('fixture.dart:29:14 flow_static_call__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Dshflow_static_call__then {
  final int n;
  Dshflow_static_call__then(this.n);
  static Dshflow_static_call__then make(int n) {
    p('fixture.dart:38:36 Dshflow_static_call__then.make');
    final r = Dshflow_static_call__then(n);
    return r;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__then b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__then() async {
  p('fixture.dart:53:14 flow_static_call__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Dshflow_static_call__listen {
  final int n;
  Dshflow_static_call__listen(this.n);
  static Dshflow_static_call__listen make(int n) {
    p('fixture.dart:63:38 Dshflow_static_call__listen.make');
    final r = Dshflow_static_call__listen(n);
    return r;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__listen b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__listen() async {
  p('fixture.dart:78:14 flow_static_call__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call__listen_async {
  final int n;
  Dshflow_static_call__listen_async(this.n);
  static Dshflow_static_call__listen_async make(int n) {
    p('fixture.dart:97:44 Dshflow_static_call__listen_async.make');
    final r = Dshflow_static_call__listen_async(n);
    return r;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:104:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__listen_async b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__listen_async() async {
  p('fixture.dart:112:14 flow_static_call__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:117:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call__awaitfor {
  final int n;
  Dshflow_static_call__awaitfor(this.n);
  static Dshflow_static_call__awaitfor make(int n) {
    p('fixture.dart:131:40 Dshflow_static_call__awaitfor.make');
    final r = Dshflow_static_call__awaitfor(n);
    return r;
  }
}

Future<void> flow_static_call__awaitfor() async {
  p('fixture.dart:138:14 flow_static_call__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__awaitfor b = .make(a);
    sink(b.n);
  }
}

class Dshctrl_1__await {
  final int n;
  Dshctrl_1__await(this.n);
  static Dshctrl_1__await make(int n) {
    p('fixture.dart:153:27 Dshctrl_1__await.make');
    final r = Dshctrl_1__await(n);
    return r;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:160:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__await b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Dshctrl_1__then {
  final int n;
  Dshctrl_1__then(this.n);
  static Dshctrl_1__then make(int n) {
    p('fixture.dart:177:26 Dshctrl_1__then.make');
    final r = Dshctrl_1__then(n);
    return r;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:184:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__then b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Dshctrl_1__listen {
  final int n;
  Dshctrl_1__listen(this.n);
  static Dshctrl_1__listen make(int n) {
    p('fixture.dart:202:28 Dshctrl_1__listen.make');
    final r = Dshctrl_1__listen(n);
    return r;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__listen b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:217:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_1__listen_async {
  final int n;
  Dshctrl_1__listen_async(this.n);
  static Dshctrl_1__listen_async make(int n) {
    p('fixture.dart:236:34 Dshctrl_1__listen_async.make');
    final r = Dshctrl_1__listen_async(n);
    return r;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:243:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__listen_async b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:251:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_1__awaitfor {
  final int n;
  Dshctrl_1__awaitfor(this.n);
  static Dshctrl_1__awaitfor make(int n) {
    p('fixture.dart:270:30 Dshctrl_1__awaitfor.make');
    final r = Dshctrl_1__awaitfor(n);
    return r;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:277:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__awaitfor b = .make(a);
    sink(b.n);
  }
}

class Dshflow_static_call_string__await {
  final String n;
  Dshflow_static_call_string__await(this.n);
  static Dshflow_static_call_string__await make(String n) {
    p('fixture.dart:292:44 Dshflow_static_call_string__await.make');
    final r = Dshflow_static_call_string__await(n);
    return r;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__await b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__await() async {
  p('fixture.dart:307:14 flow_static_call_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Dshflow_static_call_string__then {
  final String n;
  Dshflow_static_call_string__then(this.n);
  static Dshflow_static_call_string__then make(String n) {
    p('fixture.dart:316:43 Dshflow_static_call_string__then.make');
    final r = Dshflow_static_call_string__then(n);
    return r;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:323:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__then b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__then() async {
  p('fixture.dart:331:14 flow_static_call_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Dshflow_static_call_string__listen {
  final String n;
  Dshflow_static_call_string__listen(this.n);
  static Dshflow_static_call_string__listen make(String n) {
    p('fixture.dart:341:45 Dshflow_static_call_string__listen.make');
    final r = Dshflow_static_call_string__listen(n);
    return r;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:348:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__listen b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__listen() async {
  p('fixture.dart:356:14 flow_static_call_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:361:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call_string__listen_async {
  final String n;
  Dshflow_static_call_string__listen_async(this.n);
  static Dshflow_static_call_string__listen_async make(String n) {
    p('fixture.dart:375:51 Dshflow_static_call_string__listen_async.make');
    final r = Dshflow_static_call_string__listen_async(n);
    return r;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__listen_async b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__listen_async() async {
  p('fixture.dart:390:14 flow_static_call_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:395:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call_string__awaitfor {
  final String n;
  Dshflow_static_call_string__awaitfor(this.n);
  static Dshflow_static_call_string__awaitfor make(String n) {
    p('fixture.dart:409:47 Dshflow_static_call_string__awaitfor.make');
    final r = Dshflow_static_call_string__awaitfor(n);
    return r;
  }
}

Future<void> flow_static_call_string__awaitfor() async {
  p('fixture.dart:416:14 flow_static_call_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__awaitfor b = .make(a);
    sinkString(b.n);
  }
}

class Dshctrl_2__await {
  final String n;
  Dshctrl_2__await(this.n);
  static Dshctrl_2__await make(String n) {
    p('fixture.dart:431:27 Dshctrl_2__await.make');
    final r = Dshctrl_2__await(n);
    return r;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:438:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__await b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:446:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Dshctrl_2__then {
  final String n;
  Dshctrl_2__then(this.n);
  static Dshctrl_2__then make(String n) {
    p('fixture.dart:455:26 Dshctrl_2__then.make');
    final r = Dshctrl_2__then(n);
    return r;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:462:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__then b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:470:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Dshctrl_2__listen {
  final String n;
  Dshctrl_2__listen(this.n);
  static Dshctrl_2__listen make(String n) {
    p('fixture.dart:480:28 Dshctrl_2__listen.make');
    final r = Dshctrl_2__listen(n);
    return r;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:487:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__listen b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:495:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:500:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_2__listen_async {
  final String n;
  Dshctrl_2__listen_async(this.n);
  static Dshctrl_2__listen_async make(String n) {
    p('fixture.dart:514:34 Dshctrl_2__listen_async.make');
    final r = Dshctrl_2__listen_async(n);
    return r;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:521:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__listen_async b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:529:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:534:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_2__awaitfor {
  final String n;
  Dshctrl_2__awaitfor(this.n);
  static Dshctrl_2__awaitfor make(String n) {
    p('fixture.dart:548:30 Dshctrl_2__awaitfor.make');
    final r = Dshctrl_2__awaitfor(n);
    return r;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:555:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__awaitfor b = .make(a);
    sinkString(b.n);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__await': flow_static_call__await, 'flow_static_call__then': flow_static_call__then, 'flow_static_call__listen': flow_static_call__listen, 'flow_static_call__listen_async': flow_static_call__listen_async, 'flow_static_call__awaitfor': flow_static_call__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_static_call_string__await': flow_static_call_string__await, 'flow_static_call_string__then': flow_static_call_string__then, 'flow_static_call_string__listen': flow_static_call_string__listen, 'flow_static_call_string__listen_async': flow_static_call_string__listen_async, 'flow_static_call_string__awaitfor': flow_static_call_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
