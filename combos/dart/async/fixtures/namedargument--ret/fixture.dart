import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h__await({int w = 0, int h = 0}) {
  p('fixture.dart:11:5 area2flow_named_h__await');
  return h + w;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__await(h: a, w: b);
  return r;
}

Future<void> flow_named_h__await() async {
  p('fixture.dart:25:14 flow_named_h__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int area2flow_named_h__then({int w = 0, int h = 0}) {
  p('fixture.dart:32:5 area2flow_named_h__then');
  return h + w;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:13 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__then(h: a, w: b);
  return r;
}

Future<void> flow_named_h__then() async {
  p('fixture.dart:46:14 flow_named_h__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int area2flow_named_h__listen({int w = 0, int h = 0}) {
  p('fixture.dart:54:5 area2flow_named_h__listen');
  return h + w;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__listen(h: a, w: b);
  return r;
}

Future<void> flow_named_h__listen() async {
  p('fixture.dart:68:14 flow_named_h__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int area2flow_named_h__listen_async({int w = 0, int h = 0}) {
  p('fixture.dart:85:5 area2flow_named_h__listen_async');
  return h + w;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:90:13 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__listen_async(h: a, w: b);
  return r;
}

Future<void> flow_named_h__listen_async() async {
  p('fixture.dart:99:14 flow_named_h__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:104:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int area2flow_named_h__awaitfor({int w = 0, int h = 0}) {
  p('fixture.dart:116:5 area2flow_named_h__awaitfor');
  return h + w;
}

Future<void> flow_named_h__awaitfor() async {
  p('fixture.dart:121:14 flow_named_h__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__awaitfor(h: a, w: b);
    ctxGot = r;
  }
  sink(ctxGot);
}

int area2ctrl_1__await({int w = 0, int h = 0}) {
  p('fixture.dart:136:5 area2ctrl_1__await');
  return h + w;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:141:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__await(h: a, w: b);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int area2ctrl_1__then({int w = 0, int h = 0}) {
  p('fixture.dart:157:5 area2ctrl_1__then');
  return h + w;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__then(h: a, w: b);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int area2ctrl_1__listen({int w = 0, int h = 0}) {
  p('fixture.dart:179:5 area2ctrl_1__listen');
  return h + w;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__listen(h: a, w: b);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:193:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:198:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int area2ctrl_1__listen_async({int w = 0, int h = 0}) {
  p('fixture.dart:210:5 area2ctrl_1__listen_async');
  return h + w;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__listen_async(h: a, w: b);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:224:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:229:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int area2ctrl_1__awaitfor({int w = 0, int h = 0}) {
  p('fixture.dart:241:5 area2ctrl_1__awaitfor');
  return h + w;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:246:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__awaitfor(h: a, w: b);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__await': flow_named_h__await, 'flow_named_h__then': flow_named_h__then, 'flow_named_h__listen': flow_named_h__listen, 'flow_named_h__listen_async': flow_named_h__listen_async, 'flow_named_h__awaitfor': flow_named_h__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
