import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_setter_arg__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_setter_arg__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_setter_arg__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_setter_arg__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_setter_arg__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_setter_arg__await.call');
    return a;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__await() async {
  p('fixture.dart:54:14 flow_setter_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__then? next;
  int get v {
    p('fixture.dart:66:11 Fxflow_setter_arg__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:70:7 Fxflow_setter_arg__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:74:8 Fxflow_setter_arg__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:78:7 Fxflow_setter_arg__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:82:7 Fxflow_setter_arg__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:86:7 Fxflow_setter_arg__then.call');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:92:13 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__then() async {
  p('fixture.dart:104:14 flow_setter_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_setter_arg__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__listen? next;
  int get v {
    p('fixture.dart:117:11 Fxflow_setter_arg__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:121:7 Fxflow_setter_arg__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:125:8 Fxflow_setter_arg__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:129:7 Fxflow_setter_arg__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:133:7 Fxflow_setter_arg__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:137:7 Fxflow_setter_arg__listen.call');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:143:13 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__listen() async {
  p('fixture.dart:155:14 flow_setter_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:160:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_setter_arg__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__listen_async? next;
  int get v {
    p('fixture.dart:177:11 Fxflow_setter_arg__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:181:7 Fxflow_setter_arg__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:185:8 Fxflow_setter_arg__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:189:7 Fxflow_setter_arg__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:193:7 Fxflow_setter_arg__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:197:7 Fxflow_setter_arg__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:203:13 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__listen_async() async {
  p('fixture.dart:215:14 flow_setter_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_setter_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__awaitfor? next;
  int get v {
    p('fixture.dart:237:11 Fxflow_setter_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:241:7 Fxflow_setter_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:245:8 Fxflow_setter_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:249:7 Fxflow_setter_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:253:7 Fxflow_setter_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:257:7 Fxflow_setter_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_setter_arg__awaitfor() async {
  p('fixture.dart:263:14 flow_setter_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:286:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:290:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:294:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:298:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:302:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:306:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:312:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:324:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:336:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:340:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:344:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:348:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:352:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:356:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:362:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:374:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fxctrl_1__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__listen? next;
  int get v {
    p('fixture.dart:387:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:391:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:395:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:399:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:403:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:407:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:413:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:425:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:430:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__listen_async? next;
  int get v {
    p('fixture.dart:447:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:451:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:455:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:459:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:463:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:467:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:473:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:485:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:490:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__awaitfor? next;
  int get v {
    p('fixture.dart:507:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:511:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:515:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:519:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:523:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:527:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:533:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__await': flow_setter_arg__await, 'flow_setter_arg__then': flow_setter_arg__then, 'flow_setter_arg__listen': flow_setter_arg__listen, 'flow_setter_arg__listen_async': flow_setter_arg__listen_async, 'flow_setter_arg__awaitfor': flow_setter_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
