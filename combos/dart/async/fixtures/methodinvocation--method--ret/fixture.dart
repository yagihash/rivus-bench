import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_method_arg__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_method_arg__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_method_arg__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_method_arg__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_method_arg__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_method_arg__await.call');
    return a;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__await();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__await() async {
  p('fixture.dart:53:14 flow_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__then? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_method_arg__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_method_arg__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_method_arg__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_method_arg__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_method_arg__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_method_arg__then.call');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:91:13 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__then();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__then() async {
  p('fixture.dart:102:14 flow_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_method_arg__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__listen? next;
  int get v {
    p('fixture.dart:115:11 Fxflow_method_arg__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:119:7 Fxflow_method_arg__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:123:8 Fxflow_method_arg__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:127:7 Fxflow_method_arg__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:131:7 Fxflow_method_arg__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:135:7 Fxflow_method_arg__listen.call');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:141:13 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__listen();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__listen() async {
  p('fixture.dart:152:14 flow_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:157:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_method_arg__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__listen_async? next;
  int get v {
    p('fixture.dart:174:11 Fxflow_method_arg__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:178:7 Fxflow_method_arg__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:182:8 Fxflow_method_arg__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:186:7 Fxflow_method_arg__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:190:7 Fxflow_method_arg__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:194:7 Fxflow_method_arg__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:200:13 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__listen_async();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__listen_async() async {
  p('fixture.dart:211:14 flow_method_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:216:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_method_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__awaitfor? next;
  int get v {
    p('fixture.dart:233:11 Fxflow_method_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:237:7 Fxflow_method_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:241:8 Fxflow_method_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:245:7 Fxflow_method_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:249:7 Fxflow_method_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:253:7 Fxflow_method_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg__awaitfor() async {
  p('fixture.dart:259:14 flow_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__awaitfor();
    o.f = b;
    final r = o.addf(a);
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
    p('fixture.dart:281:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:285:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:289:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:293:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:297:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:301:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:307:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:318:14 ctrl_1__await');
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
    p('fixture.dart:330:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:334:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:338:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:342:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:346:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:350:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:356:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__then();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:367:14 ctrl_1__then');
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
    p('fixture.dart:380:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:384:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:388:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:392:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:396:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:400:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:406:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:417:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:422:68 func-lit');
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
    p('fixture.dart:439:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:443:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:447:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:451:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:455:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:459:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:465:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen_async();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:476:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:481:68 func-lit');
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
    p('fixture.dart:498:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:502:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:506:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:510:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:514:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:518:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:524:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__awaitfor();
    o.f = b;
    final r = o.addf(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__await': flow_method_arg__await, 'flow_method_arg__then': flow_method_arg__then, 'flow_method_arg__listen': flow_method_arg__listen, 'flow_method_arg__listen_async': flow_method_arg__listen_async, 'flow_method_arg__awaitfor': flow_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
