import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__await(int v, int w, int c) {
  p('fixture.dart:11:5 fflow_return_early__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__await(a, b, c);
  sink(r);
}

Future<void> flow_return_early__await() async {
  p('fixture.dart:29:14 flow_return_early__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int fflow_return_early__then(int v, int w, int c) {
  p('fixture.dart:35:5 fflow_return_early__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__then(a, b, c);
  sink(r);
}

Future<void> flow_return_early__then() async {
  p('fixture.dart:53:14 flow_return_early__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int fflow_return_early__listen(int v, int w, int c) {
  p('fixture.dart:60:5 fflow_return_early__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__listen(a, b, c);
  sink(r);
}

Future<void> flow_return_early__listen() async {
  p('fixture.dart:78:14 flow_return_early__listen');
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

int fflow_return_early__listen_async(int v, int w, int c) {
  p('fixture.dart:94:5 fflow_return_early__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:102:14 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__listen_async(a, b, c);
  sink(r);
}

Future<void> flow_return_early__listen_async() async {
  p('fixture.dart:112:14 flow_return_early__listen_async');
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

int fflow_return_early__awaitfor(int v, int w, int c) {
  p('fixture.dart:128:5 fflow_return_early__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_early__awaitfor() async {
  p('fixture.dart:136:14 flow_return_early__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__awaitfor(a, b, c);
    sink(r);
  }
}

int fflow_return_cond__await(int v, int w, int c) {
  p('fixture.dart:150:5 fflow_return_cond__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:158:14 ctxAwaitI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__await(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__await() async {
  p('fixture.dart:168:14 flow_return_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int fflow_return_cond__then(int v, int w, int c) {
  p('fixture.dart:174:5 fflow_return_cond__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:182:14 ctxThenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__then(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__then() async {
  p('fixture.dart:192:14 flow_return_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int fflow_return_cond__listen(int v, int w, int c) {
  p('fixture.dart:199:5 fflow_return_cond__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:207:14 ctxListenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__listen(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__listen() async {
  p('fixture.dart:217:14 flow_return_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fflow_return_cond__listen_async(int v, int w, int c) {
  p('fixture.dart:233:5 fflow_return_cond__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:241:14 ctxListenAI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__listen_async(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__listen_async() async {
  p('fixture.dart:251:14 flow_return_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fflow_return_cond__awaitfor(int v, int w, int c) {
  p('fixture.dart:267:5 fflow_return_cond__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_cond__awaitfor() async {
  p('fixture.dart:275:14 flow_return_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__awaitfor(a, b, c);
    sink(r);
  }
}

int fctrl_1__await(int v, int w, int c) {
  p('fixture.dart:289:5 fctrl_1__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:297:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__await(a, b, c);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:307:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int fctrl_1__then(int v, int w, int c) {
  p('fixture.dart:313:5 fctrl_1__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:321:14 ctxThenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__then(a, b, c);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:331:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int fctrl_1__listen(int v, int w, int c) {
  p('fixture.dart:338:5 fctrl_1__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:346:14 ctxListenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__listen(a, b, c);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:356:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:361:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fctrl_1__listen_async(int v, int w, int c) {
  p('fixture.dart:372:5 fctrl_1__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:380:14 ctxListenAC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__listen_async(a, b, c);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:390:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:395:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fctrl_1__awaitfor(int v, int w, int c) {
  p('fixture.dart:406:5 fctrl_1__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:414:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__awaitfor(a, b, c);
    sink(r);
  }
}

String fflow_return_early_string__await(String v, String w, int c) {
  p('fixture.dart:428:8 fflow_return_early_string__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:436:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__await(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__await() async {
  p('fixture.dart:446:14 flow_return_early_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String fflow_return_early_string__then(String v, String w, int c) {
  p('fixture.dart:452:8 fflow_return_early_string__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:460:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__then(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__then() async {
  p('fixture.dart:470:14 flow_return_early_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String fflow_return_early_string__listen(String v, String w, int c) {
  p('fixture.dart:477:8 fflow_return_early_string__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:485:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__listen(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__listen() async {
  p('fixture.dart:495:14 flow_return_early_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:500:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fflow_return_early_string__listen_async(String v, String w, int c) {
  p('fixture.dart:511:8 fflow_return_early_string__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:519:14 ctxListenASE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__listen_async(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__listen_async() async {
  p('fixture.dart:529:14 flow_return_early_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:534:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fflow_return_early_string__awaitfor(String v, String w, int c) {
  p('fixture.dart:545:8 fflow_return_early_string__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_early_string__awaitfor() async {
  p('fixture.dart:553:14 flow_return_early_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__awaitfor(a, b, c);
    sinkString(r);
  }
}

String fctrl_2__await(String v, String w, int c) {
  p('fixture.dart:567:8 fctrl_2__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:575:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__await(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:585:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String fctrl_2__then(String v, String w, int c) {
  p('fixture.dart:591:8 fctrl_2__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:599:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__then(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:609:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String fctrl_2__listen(String v, String w, int c) {
  p('fixture.dart:616:8 fctrl_2__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:624:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__listen(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:634:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:639:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fctrl_2__listen_async(String v, String w, int c) {
  p('fixture.dart:650:8 fctrl_2__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:658:14 ctxListenASC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__listen_async(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:668:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:673:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fctrl_2__awaitfor(String v, String w, int c) {
  p('fixture.dart:684:8 fctrl_2__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:692:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__awaitfor(a, b, c);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__await': flow_return_early__await, 'flow_return_early__then': flow_return_early__then, 'flow_return_early__listen': flow_return_early__listen, 'flow_return_early__listen_async': flow_return_early__listen_async, 'flow_return_early__awaitfor': flow_return_early__awaitfor, 'flow_return_cond__await': flow_return_cond__await, 'flow_return_cond__then': flow_return_cond__then, 'flow_return_cond__listen': flow_return_cond__listen, 'flow_return_cond__listen_async': flow_return_cond__listen_async, 'flow_return_cond__awaitfor': flow_return_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_return_early_string__await': flow_return_early_string__await, 'flow_return_early_string__then': flow_return_early_string__then, 'flow_return_early_string__listen': flow_return_early_string__listen, 'flow_return_early_string__listen_async': flow_return_early_string__listen_async, 'flow_return_early_string__awaitfor': flow_return_early_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
