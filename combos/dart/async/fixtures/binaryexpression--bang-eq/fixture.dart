import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__await(int v) {
  p('fixture.dart:11:5 kflow_left__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__await(l0);
  final rr = kflow_left__await(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__await() async {
  p('fixture.dart:29:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int kflow_left__then(int v) {
  p('fixture.dart:35:5 kflow_left__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:42:14 ctxThenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__then(l0);
  final rr = kflow_left__then(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__then() async {
  p('fixture.dart:53:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int kflow_left__listen(int v) {
  p('fixture.dart:60:5 kflow_left__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:67:14 ctxListenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__listen(l0);
  final rr = kflow_left__listen(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:78:14 flow_left__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int kflow_left__listen_async(int v) {
  p('fixture.dart:94:5 kflow_left__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:101:14 ctxListenAI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__listen_async(l0);
  final rr = kflow_left__listen_async(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__listen_async() async {
  p('fixture.dart:112:14 flow_left__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:117:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int kflow_left__awaitfor(int v) {
  p('fixture.dart:128:5 kflow_left__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:135:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__awaitfor(l0);
    final rr = kflow_left__awaitfor(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

int kctrl_1__await(int v) {
  p('fixture.dart:150:5 kctrl_1__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:157:14 ctxAwaitC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__await(l0);
  final rr = kctrl_1__await(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int kctrl_1__then(int v) {
  p('fixture.dart:174:5 kctrl_1__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:181:14 ctxThenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__then(l0);
  final rr = kctrl_1__then(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int kctrl_1__listen(int v) {
  p('fixture.dart:199:5 kctrl_1__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:206:14 ctxListenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__listen(l0);
  final rr = kctrl_1__listen(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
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

int kctrl_1__listen_async(int v) {
  p('fixture.dart:233:5 kctrl_1__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:240:14 ctxListenAC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__listen_async(l0);
  final rr = kctrl_1__listen_async(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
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

int kctrl_1__awaitfor(int v) {
  p('fixture.dart:267:5 kctrl_1__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:274:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__awaitfor(l0);
    final rr = kctrl_1__awaitfor(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

String kflow_left_string__await(String v) {
  p('fixture.dart:289:8 kflow_left_string__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:296:14 ctxAwaitSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__await(l0);
  final rr = kflow_left_string__await(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__await() async {
  p('fixture.dart:307:14 flow_left_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

String kflow_left_string__then(String v) {
  p('fixture.dart:313:8 kflow_left_string__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:320:14 ctxThenSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__then(l0);
  final rr = kflow_left_string__then(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__then() async {
  p('fixture.dart:331:14 flow_left_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

String kflow_left_string__listen(String v) {
  p('fixture.dart:338:8 kflow_left_string__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:345:14 ctxListenSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__listen(l0);
  final rr = kflow_left_string__listen(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__listen() async {
  p('fixture.dart:356:14 flow_left_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:361:74 func-lit');
    ctxPending = ctxListenSI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String kflow_left_string__listen_async(String v) {
  p('fixture.dart:372:8 kflow_left_string__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenASI(String ctxSrc) async {
  p('fixture.dart:379:14 ctxListenASI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__listen_async(l0);
  final rr = kflow_left_string__listen_async(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__listen_async() async {
  p('fixture.dart:390:14 flow_left_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:395:74 func-lit');
    ctxPending = ctxListenASI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String kflow_left_string__awaitfor(String v) {
  p('fixture.dart:406:8 kflow_left_string__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> flow_left_string__awaitfor() async {
  p('fixture.dart:413:14 flow_left_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__awaitfor(l0);
    final rr = kflow_left_string__awaitfor(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

String kctrl_2__await(String v) {
  p('fixture.dart:428:8 kctrl_2__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:435:14 ctxAwaitSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__await(l0);
  final rr = kctrl_2__await(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:446:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String kctrl_2__then(String v) {
  p('fixture.dart:452:8 kctrl_2__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:459:14 ctxThenSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__then(l0);
  final rr = kctrl_2__then(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:470:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String kctrl_2__listen(String v) {
  p('fixture.dart:477:8 kctrl_2__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:484:14 ctxListenSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__listen(l0);
  final rr = kctrl_2__listen(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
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

String kctrl_2__listen_async(String v) {
  p('fixture.dart:511:8 kctrl_2__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:518:14 ctxListenASC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__listen_async(l0);
  final rr = kctrl_2__listen_async(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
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

String kctrl_2__awaitfor(String v) {
  p('fixture.dart:545:8 kctrl_2__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:552:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__awaitfor(l0);
    final rr = kctrl_2__awaitfor(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__listen_async': flow_left__listen_async, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_left_string__await': flow_left_string__await, 'flow_left_string__then': flow_left_string__then, 'flow_left_string__listen': flow_left_string__listen, 'flow_left_string__listen_async': flow_left_string__listen_async, 'flow_left_string__awaitfor': flow_left_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
