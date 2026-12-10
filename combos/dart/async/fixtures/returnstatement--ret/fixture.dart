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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__await(a, b, c);
  return r;
}

Future<void> flow_return_early__await() async {
  p('fixture.dart:29:14 flow_return_early__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int fflow_return_early__then(int v, int w, int c) {
  p('fixture.dart:36:5 fflow_return_early__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__then(a, b, c);
  return r;
}

Future<void> flow_return_early__then() async {
  p('fixture.dart:54:14 flow_return_early__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int fflow_return_early__listen(int v, int w, int c) {
  p('fixture.dart:62:5 fflow_return_early__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__listen(a, b, c);
  return r;
}

Future<void> flow_return_early__listen() async {
  p('fixture.dart:80:14 flow_return_early__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fflow_return_early__listen_async(int v, int w, int c) {
  p('fixture.dart:97:5 fflow_return_early__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:105:13 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__listen_async(a, b, c);
  return r;
}

Future<void> flow_return_early__listen_async() async {
  p('fixture.dart:115:14 flow_return_early__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fflow_return_early__awaitfor(int v, int w, int c) {
  p('fixture.dart:132:5 fflow_return_early__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_early__awaitfor() async {
  p('fixture.dart:140:14 flow_return_early__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__awaitfor(a, b, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

int fflow_return_cond__await(int v, int w, int c) {
  p('fixture.dart:156:5 fflow_return_cond__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:164:13 ctxAwaitI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__await(a, b, c);
  return r;
}

Future<void> flow_return_cond__await() async {
  p('fixture.dart:174:14 flow_return_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

int fflow_return_cond__then(int v, int w, int c) {
  p('fixture.dart:181:5 fflow_return_cond__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:189:13 ctxThenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__then(a, b, c);
  return r;
}

Future<void> flow_return_cond__then() async {
  p('fixture.dart:199:14 flow_return_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

int fflow_return_cond__listen(int v, int w, int c) {
  p('fixture.dart:207:5 fflow_return_cond__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__listen(a, b, c);
  return r;
}

Future<void> flow_return_cond__listen() async {
  p('fixture.dart:225:14 flow_return_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fflow_return_cond__listen_async(int v, int w, int c) {
  p('fixture.dart:242:5 fflow_return_cond__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:250:13 ctxListenAI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__listen_async(a, b, c);
  return r;
}

Future<void> flow_return_cond__listen_async() async {
  p('fixture.dart:260:14 flow_return_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fflow_return_cond__awaitfor(int v, int w, int c) {
  p('fixture.dart:277:5 fflow_return_cond__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_cond__awaitfor() async {
  p('fixture.dart:285:14 flow_return_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__awaitfor(a, b, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

int fctrl_1__await(int v, int w, int c) {
  p('fixture.dart:301:5 fctrl_1__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:309:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__await(a, b, c);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:319:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int fctrl_1__then(int v, int w, int c) {
  p('fixture.dart:326:5 fctrl_1__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:334:13 ctxThenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__then(a, b, c);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:344:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int fctrl_1__listen(int v, int w, int c) {
  p('fixture.dart:352:5 fctrl_1__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:360:13 ctxListenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__listen(a, b, c);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:370:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:375:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fctrl_1__listen_async(int v, int w, int c) {
  p('fixture.dart:387:5 fctrl_1__listen_async');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:395:13 ctxListenAC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__listen_async(a, b, c);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:405:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:410:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int fctrl_1__awaitfor(int v, int w, int c) {
  p('fixture.dart:422:5 fctrl_1__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:430:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__awaitfor(a, b, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__await': flow_return_early__await, 'flow_return_early__then': flow_return_early__then, 'flow_return_early__listen': flow_return_early__listen, 'flow_return_early__listen_async': flow_return_early__listen_async, 'flow_return_early__awaitfor': flow_return_early__awaitfor, 'flow_return_cond__await': flow_return_cond__await, 'flow_return_cond__then': flow_return_cond__then, 'flow_return_cond__listen': flow_return_cond__listen, 'flow_return_cond__listen_async': flow_return_cond__listen_async, 'flow_return_cond__awaitfor': flow_return_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
