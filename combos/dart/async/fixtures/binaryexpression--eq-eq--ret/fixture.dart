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

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:18:13 ctxAwaitI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__await(l0);
  final rr = kflow_left__await(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__await() async {
  p('fixture.dart:29:14 flow_left__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

int kflow_left__then(int v) {
  p('fixture.dart:36:5 kflow_left__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:43:13 ctxThenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__then(l0);
  final rr = kflow_left__then(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__then() async {
  p('fixture.dart:54:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

int kflow_left__listen(int v) {
  p('fixture.dart:62:5 kflow_left__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:69:13 ctxListenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__listen(l0);
  final rr = kflow_left__listen(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__listen() async {
  p('fixture.dart:80:14 flow_left__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int kflow_left__listen_async(int v) {
  p('fixture.dart:97:5 kflow_left__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:104:13 ctxListenAI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__listen_async(l0);
  final rr = kflow_left__listen_async(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__listen_async() async {
  p('fixture.dart:115:14 flow_left__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int kflow_left__awaitfor(int v) {
  p('fixture.dart:132:5 kflow_left__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:139:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__awaitfor(l0);
    final rr = kflow_left__awaitfor(r0);
    final r = l == rr;
    ctxGot = r ? 1 : 0;
  }
  sink(ctxGot);
}

int kctrl_1__await(int v) {
  p('fixture.dart:156:5 kctrl_1__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:163:13 ctxAwaitC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__await(l0);
  final rr = kctrl_1__await(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int kctrl_1__then(int v) {
  p('fixture.dart:181:5 kctrl_1__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:188:13 ctxThenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__then(l0);
  final rr = kctrl_1__then(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int kctrl_1__listen(int v) {
  p('fixture.dart:207:5 kctrl_1__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:214:13 ctxListenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__listen(l0);
  final rr = kctrl_1__listen(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int kctrl_1__listen_async(int v) {
  p('fixture.dart:242:5 kctrl_1__listen_async');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:249:13 ctxListenAC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__listen_async(l0);
  final rr = kctrl_1__listen_async(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int kctrl_1__awaitfor(int v) {
  p('fixture.dart:277:5 kctrl_1__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:284:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__awaitfor(l0);
    final rr = kctrl_1__awaitfor(r0);
    final r = l == rr;
    ctxGot = r ? 1 : 0;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__listen_async': flow_left__listen_async, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
