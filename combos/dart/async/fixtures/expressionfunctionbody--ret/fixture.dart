import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__await(int v) => v; // @p 48-49 fixture.dart:11:5 giveflow_arrow_body_result__await

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:13:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__await(a);
  return r;
}

Future<void> flow_arrow_body_result__await() async {
  p('fixture.dart:21:14 flow_arrow_body_result__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int giveflow_arrow_body_result__then(int v) => v; // @p 47-48 fixture.dart:28:5 giveflow_arrow_body_result__then

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__then(a);
  return r;
}

Future<void> flow_arrow_body_result__then() async {
  p('fixture.dart:38:14 flow_arrow_body_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int giveflow_arrow_body_result__listen(int v) => v; // @p 49-50 fixture.dart:46:5 giveflow_arrow_body_result__listen

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__listen(a);
  return r;
}

Future<void> flow_arrow_body_result__listen() async {
  p('fixture.dart:56:14 flow_arrow_body_result__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:61:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int giveflow_arrow_body_result__listen_async(int v) => v; // @p 55-56 fixture.dart:73:5 giveflow_arrow_body_result__listen_async

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__listen_async(a);
  return r;
}

Future<void> flow_arrow_body_result__listen_async() async {
  p('fixture.dart:83:14 flow_arrow_body_result__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int giveflow_arrow_body_result__awaitfor(int v) => v; // @p 51-52 fixture.dart:100:5 giveflow_arrow_body_result__awaitfor

Future<void> flow_arrow_body_result__awaitfor() async {
  p('fixture.dart:102:14 flow_arrow_body_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__awaitfor(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

int givectrl_1__await(int v) => v; // @p 32-33 fixture.dart:116:5 givectrl_1__await

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:118:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__await(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:126:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int givectrl_1__then(int v) => v; // @p 31-32 fixture.dart:133:5 givectrl_1__then

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:135:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__then(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:143:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int givectrl_1__listen(int v) => v; // @p 33-34 fixture.dart:151:5 givectrl_1__listen

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:153:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__listen(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:161:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int givectrl_1__listen_async(int v) => v; // @p 39-40 fixture.dart:178:5 givectrl_1__listen_async

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:180:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__listen_async(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:188:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:193:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int givectrl_1__awaitfor(int v) => v; // @p 35-36 fixture.dart:205:5 givectrl_1__awaitfor

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:207:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__awaitfor(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__await': flow_arrow_body_result__await, 'flow_arrow_body_result__then': flow_arrow_body_result__then, 'flow_arrow_body_result__listen': flow_arrow_body_result__listen, 'flow_arrow_body_result__listen_async': flow_arrow_body_result__listen_async, 'flow_arrow_body_result__awaitfor': flow_arrow_body_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
