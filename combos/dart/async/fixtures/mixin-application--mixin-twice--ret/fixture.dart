import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice__await {
  int pass(int v) {
    p('fixture.dart:12:7 Fiflow_mixin_twice__await.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__await on Fiflow_mixin_twice__await {
  int pass(int v) {
    p('fixture.dart:19:7 Seflow_mixin_twice__await.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__await with Fiflow_mixin_twice__await, Seflow_mixin_twice__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__await();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__await() async {
  p('fixture.dart:36:14 flow_mixin_twice__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__then {
  int pass(int v) {
    p('fixture.dart:44:7 Fiflow_mixin_twice__then.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__then on Fiflow_mixin_twice__then {
  int pass(int v) {
    p('fixture.dart:51:7 Seflow_mixin_twice__then.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__then with Fiflow_mixin_twice__then, Seflow_mixin_twice__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__then();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__then() async {
  p('fixture.dart:68:14 flow_mixin_twice__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__listen {
  int pass(int v) {
    p('fixture.dart:77:7 Fiflow_mixin_twice__listen.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__listen on Fiflow_mixin_twice__listen {
  int pass(int v) {
    p('fixture.dart:84:7 Seflow_mixin_twice__listen.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__listen with Fiflow_mixin_twice__listen, Seflow_mixin_twice__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:92:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__listen();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__listen() async {
  p('fixture.dart:101:14 flow_mixin_twice__listen');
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

mixin Fiflow_mixin_twice__listen_async {
  int pass(int v) {
    p('fixture.dart:119:7 Fiflow_mixin_twice__listen_async.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__listen_async on Fiflow_mixin_twice__listen_async {
  int pass(int v) {
    p('fixture.dart:126:7 Seflow_mixin_twice__listen_async.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__listen_async with Fiflow_mixin_twice__listen_async, Seflow_mixin_twice__listen_async {}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:134:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_twice__listen_async() async {
  p('fixture.dart:143:14 flow_mixin_twice__listen_async');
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

mixin Fiflow_mixin_twice__awaitfor {
  int pass(int v) {
    p('fixture.dart:161:7 Fiflow_mixin_twice__awaitfor.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__awaitfor on Fiflow_mixin_twice__awaitfor {
  int pass(int v) {
    p('fixture.dart:168:7 Seflow_mixin_twice__awaitfor.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__awaitfor with Fiflow_mixin_twice__awaitfor, Seflow_mixin_twice__awaitfor {}

Future<void> flow_mixin_twice__awaitfor() async {
  p('fixture.dart:176:14 flow_mixin_twice__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

mixin Fictrl_1__await {
  int pass(int v) {
    p('fixture.dart:192:7 Fictrl_1__await.pass');
    return v;
  }
}

mixin Sectrl_1__await on Fictrl_1__await {
  int pass(int v) {
    p('fixture.dart:199:7 Sectrl_1__await.pass');
    return super.pass(v);
  }
}

class Htctrl_1__await with Fictrl_1__await, Sectrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__await();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:216:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

mixin Fictrl_1__then {
  int pass(int v) {
    p('fixture.dart:224:7 Fictrl_1__then.pass');
    return v;
  }
}

mixin Sectrl_1__then on Fictrl_1__then {
  int pass(int v) {
    p('fixture.dart:231:7 Sectrl_1__then.pass');
    return super.pass(v);
  }
}

class Htctrl_1__then with Fictrl_1__then, Sectrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:239:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__then();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:248:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

mixin Fictrl_1__listen {
  int pass(int v) {
    p('fixture.dart:257:7 Fictrl_1__listen.pass');
    return v;
  }
}

mixin Sectrl_1__listen on Fictrl_1__listen {
  int pass(int v) {
    p('fixture.dart:264:7 Sectrl_1__listen.pass');
    return super.pass(v);
  }
}

class Htctrl_1__listen with Fictrl_1__listen, Sectrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:272:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__listen();
  final r = h.pass(a);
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

mixin Fictrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:299:7 Fictrl_1__listen_async.pass');
    return v;
  }
}

mixin Sectrl_1__listen_async on Fictrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:306:7 Sectrl_1__listen_async.pass');
    return super.pass(v);
  }
}

class Htctrl_1__listen_async with Fictrl_1__listen_async, Sectrl_1__listen_async {}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:314:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__listen_async();
  final r = h.pass(a);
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

mixin Fictrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:341:7 Fictrl_1__awaitfor.pass');
    return v;
  }
}

mixin Sectrl_1__awaitfor on Fictrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:348:7 Sectrl_1__awaitfor.pass');
    return super.pass(v);
  }
}

class Htctrl_1__awaitfor with Fictrl_1__awaitfor, Sectrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:356:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice__await': flow_mixin_twice__await, 'flow_mixin_twice__then': flow_mixin_twice__then, 'flow_mixin_twice__listen': flow_mixin_twice__listen, 'flow_mixin_twice__listen_async': flow_mixin_twice__listen_async, 'flow_mixin_twice__awaitfor': flow_mixin_twice__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
