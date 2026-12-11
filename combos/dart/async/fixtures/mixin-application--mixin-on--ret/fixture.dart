import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on__await {
  int core(int v) {
    p('fixture.dart:12:7 Boflow_mixin_on__await.core');
    return v;
  }
}

mixin Rcflow_mixin_on__await on Boflow_mixin_on__await {
  int reach(int v) {
    p('fixture.dart:19:7 Rcflow_mixin_on__await.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__await extends Boflow_mixin_on__await with Rcflow_mixin_on__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__await();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__await() async {
  p('fixture.dart:36:14 flow_mixin_on__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Boflow_mixin_on__then {
  int core(int v) {
    p('fixture.dart:44:7 Boflow_mixin_on__then.core');
    return v;
  }
}

mixin Rcflow_mixin_on__then on Boflow_mixin_on__then {
  int reach(int v) {
    p('fixture.dart:51:7 Rcflow_mixin_on__then.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__then extends Boflow_mixin_on__then with Rcflow_mixin_on__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__then();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__then() async {
  p('fixture.dart:68:14 flow_mixin_on__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Boflow_mixin_on__listen {
  int core(int v) {
    p('fixture.dart:77:7 Boflow_mixin_on__listen.core');
    return v;
  }
}

mixin Rcflow_mixin_on__listen on Boflow_mixin_on__listen {
  int reach(int v) {
    p('fixture.dart:84:7 Rcflow_mixin_on__listen.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__listen extends Boflow_mixin_on__listen with Rcflow_mixin_on__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:92:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__listen();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__listen() async {
  p('fixture.dart:101:14 flow_mixin_on__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:106:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Boflow_mixin_on__listen_async {
  int core(int v) {
    p('fixture.dart:119:7 Boflow_mixin_on__listen_async.core');
    return v;
  }
}

mixin Rcflow_mixin_on__listen_async on Boflow_mixin_on__listen_async {
  int reach(int v) {
    p('fixture.dart:126:7 Rcflow_mixin_on__listen_async.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__listen_async extends Boflow_mixin_on__listen_async with Rcflow_mixin_on__listen_async {}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:134:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__listen_async();
  final r = h.reach(a);
  return r;
}

Future<void> flow_mixin_on__listen_async() async {
  p('fixture.dart:143:14 flow_mixin_on__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:148:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Boflow_mixin_on__awaitfor {
  int core(int v) {
    p('fixture.dart:161:7 Boflow_mixin_on__awaitfor.core');
    return v;
  }
}

mixin Rcflow_mixin_on__awaitfor on Boflow_mixin_on__awaitfor {
  int reach(int v) {
    p('fixture.dart:168:7 Rcflow_mixin_on__awaitfor.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__awaitfor extends Boflow_mixin_on__awaitfor with Rcflow_mixin_on__awaitfor {}

Future<void> flow_mixin_on__awaitfor() async {
  p('fixture.dart:176:14 flow_mixin_on__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__awaitfor();
    final r = h.reach(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Boctrl_1__await {
  int core(int v) {
    p('fixture.dart:192:7 Boctrl_1__await.core');
    return v;
  }
}

mixin Rcctrl_1__await on Boctrl_1__await {
  int reach(int v) {
    p('fixture.dart:199:7 Rcctrl_1__await.reach');
    return core(v);
  }
}

class Hoctrl_1__await extends Boctrl_1__await with Rcctrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__await();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:216:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Boctrl_1__then {
  int core(int v) {
    p('fixture.dart:224:7 Boctrl_1__then.core');
    return v;
  }
}

mixin Rcctrl_1__then on Boctrl_1__then {
  int reach(int v) {
    p('fixture.dart:231:7 Rcctrl_1__then.reach');
    return core(v);
  }
}

class Hoctrl_1__then extends Boctrl_1__then with Rcctrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:239:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__then();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:248:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Boctrl_1__listen {
  int core(int v) {
    p('fixture.dart:257:7 Boctrl_1__listen.core');
    return v;
  }
}

mixin Rcctrl_1__listen on Boctrl_1__listen {
  int reach(int v) {
    p('fixture.dart:264:7 Rcctrl_1__listen.reach');
    return core(v);
  }
}

class Hoctrl_1__listen extends Boctrl_1__listen with Rcctrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:272:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__listen();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:281:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:286:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Boctrl_1__listen_async {
  int core(int v) {
    p('fixture.dart:299:7 Boctrl_1__listen_async.core');
    return v;
  }
}

mixin Rcctrl_1__listen_async on Boctrl_1__listen_async {
  int reach(int v) {
    p('fixture.dart:306:7 Rcctrl_1__listen_async.reach');
    return core(v);
  }
}

class Hoctrl_1__listen_async extends Boctrl_1__listen_async with Rcctrl_1__listen_async {}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:314:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__listen_async();
  final r = h.reach(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:323:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:328:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Boctrl_1__awaitfor {
  int core(int v) {
    p('fixture.dart:341:7 Boctrl_1__awaitfor.core');
    return v;
  }
}

mixin Rcctrl_1__awaitfor on Boctrl_1__awaitfor {
  int reach(int v) {
    p('fixture.dart:348:7 Rcctrl_1__awaitfor.reach');
    return core(v);
  }
}

class Hoctrl_1__awaitfor extends Boctrl_1__awaitfor with Rcctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:356:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__awaitfor();
    final r = h.reach(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__await': flow_mixin_on__await, 'flow_mixin_on__then': flow_mixin_on__then, 'flow_mixin_on__listen': flow_mixin_on__listen, 'flow_mixin_on__listen_async': flow_mixin_on__listen_async, 'flow_mixin_on__awaitfor': flow_mixin_on__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
