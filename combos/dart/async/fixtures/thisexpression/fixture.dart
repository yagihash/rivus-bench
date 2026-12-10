import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__await {
  int v = 0;
  Cellflow_this_field_chain__await put(int x) {
    p('fixture.dart:13:36 Cellflow_this_field_chain__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__await();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__await() async {
  p('fixture.dart:30:14 flow_this_field_chain__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Cellflow_this_field_chain__then {
  int v = 0;
  Cellflow_this_field_chain__then put(int x) {
    p('fixture.dart:38:35 Cellflow_this_field_chain__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__then();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__then() async {
  p('fixture.dart:55:14 flow_this_field_chain__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Cellflow_this_field_chain__listen {
  int v = 0;
  Cellflow_this_field_chain__listen put(int x) {
    p('fixture.dart:64:37 Cellflow_this_field_chain__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:71:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__listen() async {
  p('fixture.dart:81:14 flow_this_field_chain__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:86:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellflow_this_field_chain__listen_async {
  int v = 0;
  Cellflow_this_field_chain__listen_async put(int x) {
    p('fixture.dart:99:43 Cellflow_this_field_chain__listen_async.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:106:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__listen_async();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__listen_async() async {
  p('fixture.dart:116:14 flow_this_field_chain__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:121:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellflow_this_field_chain__awaitfor {
  int v = 0;
  Cellflow_this_field_chain__awaitfor put(int x) {
    p('fixture.dart:134:39 Cellflow_this_field_chain__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> flow_this_field_chain__awaitfor() async {
  p('fixture.dart:141:14 flow_this_field_chain__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

class Cellctrl_1__await {
  int v = 0;
  Cellctrl_1__await put(int x) {
    p('fixture.dart:157:21 Cellctrl_1__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:164:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__await();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Cellctrl_1__then {
  int v = 0;
  Cellctrl_1__then put(int x) {
    p('fixture.dart:182:20 Cellctrl_1__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__then();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Cellctrl_1__listen {
  int v = 0;
  Cellctrl_1__listen put(int x) {
    p('fixture.dart:208:22 Cellctrl_1__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:215:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellctrl_1__listen_async {
  int v = 0;
  Cellctrl_1__listen_async put(int x) {
    p('fixture.dart:243:28 Cellctrl_1__listen_async.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:250:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__listen_async();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellctrl_1__awaitfor {
  int v = 0;
  Cellctrl_1__awaitfor put(int x) {
    p('fixture.dart:278:24 Cellctrl_1__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:285:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

class Cellflow_this_field_chain_string__await {
  String v = "";
  Cellflow_this_field_chain_string__await put(String x) {
    p('fixture.dart:301:43 Cellflow_this_field_chain_string__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:308:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__await();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__await() async {
  p('fixture.dart:318:14 flow_this_field_chain_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Cellflow_this_field_chain_string__then {
  String v = "";
  Cellflow_this_field_chain_string__then put(String x) {
    p('fixture.dart:326:42 Cellflow_this_field_chain_string__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:333:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__then();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__then() async {
  p('fixture.dart:343:14 flow_this_field_chain_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Cellflow_this_field_chain_string__listen {
  String v = "";
  Cellflow_this_field_chain_string__listen put(String x) {
    p('fixture.dart:352:44 Cellflow_this_field_chain_string__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:359:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__listen() async {
  p('fixture.dart:369:14 flow_this_field_chain_string__listen');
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

class Cellflow_this_field_chain_string__listen_async {
  String v = "";
  Cellflow_this_field_chain_string__listen_async put(String x) {
    p('fixture.dart:387:50 Cellflow_this_field_chain_string__listen_async.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:394:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__listen_async();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__listen_async() async {
  p('fixture.dart:404:14 flow_this_field_chain_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:409:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellflow_this_field_chain_string__awaitfor {
  String v = "";
  Cellflow_this_field_chain_string__awaitfor put(String x) {
    p('fixture.dart:422:46 Cellflow_this_field_chain_string__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> flow_this_field_chain_string__awaitfor() async {
  p('fixture.dart:429:14 flow_this_field_chain_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

class Cellctrl_2__await {
  String v = "";
  Cellctrl_2__await put(String x) {
    p('fixture.dart:445:21 Cellctrl_2__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:452:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__await();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:462:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Cellctrl_2__then {
  String v = "";
  Cellctrl_2__then put(String x) {
    p('fixture.dart:470:20 Cellctrl_2__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:477:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__then();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:487:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Cellctrl_2__listen {
  String v = "";
  Cellctrl_2__listen put(String x) {
    p('fixture.dart:496:22 Cellctrl_2__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:503:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:513:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:518:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cellctrl_2__listen_async {
  String v = "";
  Cellctrl_2__listen_async put(String x) {
    p('fixture.dart:531:28 Cellctrl_2__listen_async.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:538:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__listen_async();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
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

class Cellctrl_2__awaitfor {
  String v = "";
  Cellctrl_2__awaitfor put(String x) {
    p('fixture.dart:566:24 Cellctrl_2__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:573:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__await': flow_this_field_chain__await, 'flow_this_field_chain__then': flow_this_field_chain__then, 'flow_this_field_chain__listen': flow_this_field_chain__listen, 'flow_this_field_chain__listen_async': flow_this_field_chain__listen_async, 'flow_this_field_chain__awaitfor': flow_this_field_chain__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_this_field_chain_string__await': flow_this_field_chain_string__await, 'flow_this_field_chain_string__then': flow_this_field_chain_string__then, 'flow_this_field_chain_string__listen': flow_this_field_chain_string__listen, 'flow_this_field_chain_string__listen_async': flow_this_field_chain_string__listen_async, 'flow_this_field_chain_string__awaitfor': flow_this_field_chain_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
