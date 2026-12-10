import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_implicit_call_arg_result__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_implicit_call_arg_result__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_implicit_call_arg_result__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_implicit_call_arg_result__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_implicit_call_arg_result__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_implicit_call_arg_result__await.call');
    return a;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__await();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__await() async {
  p('fixture.dart:51:14 flow_implicit_call_arg_result__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__then? next;
  int get v {
    p('fixture.dart:63:11 Fxflow_implicit_call_arg_result__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:67:7 Fxflow_implicit_call_arg_result__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:71:8 Fxflow_implicit_call_arg_result__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:75:7 Fxflow_implicit_call_arg_result__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:79:7 Fxflow_implicit_call_arg_result__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:83:7 Fxflow_implicit_call_arg_result__then.call');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:89:13 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__then();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__then() async {
  p('fixture.dart:98:14 flow_implicit_call_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__listen? next;
  int get v {
    p('fixture.dart:111:11 Fxflow_implicit_call_arg_result__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:115:7 Fxflow_implicit_call_arg_result__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:119:8 Fxflow_implicit_call_arg_result__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:123:7 Fxflow_implicit_call_arg_result__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:127:7 Fxflow_implicit_call_arg_result__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:131:7 Fxflow_implicit_call_arg_result__listen.call');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:137:13 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__listen();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__listen() async {
  p('fixture.dart:146:14 flow_implicit_call_arg_result__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:151:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_implicit_call_arg_result__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__listen_async? next;
  int get v {
    p('fixture.dart:168:11 Fxflow_implicit_call_arg_result__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:172:7 Fxflow_implicit_call_arg_result__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:176:8 Fxflow_implicit_call_arg_result__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:180:7 Fxflow_implicit_call_arg_result__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:184:7 Fxflow_implicit_call_arg_result__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:188:7 Fxflow_implicit_call_arg_result__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:194:13 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__listen_async();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__listen_async() async {
  p('fixture.dart:203:14 flow_implicit_call_arg_result__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:208:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_implicit_call_arg_result__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__awaitfor? next;
  int get v {
    p('fixture.dart:225:11 Fxflow_implicit_call_arg_result__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:229:7 Fxflow_implicit_call_arg_result__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:233:8 Fxflow_implicit_call_arg_result__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:237:7 Fxflow_implicit_call_arg_result__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:241:7 Fxflow_implicit_call_arg_result__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:245:7 Fxflow_implicit_call_arg_result__awaitfor.call');
    return a;
  }
}

Future<void> flow_implicit_call_arg_result__awaitfor() async {
  p('fixture.dart:251:14 flow_implicit_call_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__awaitfor();
    final r = o(a);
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
    p('fixture.dart:271:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:275:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:279:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:283:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:287:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:291:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:297:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:306:14 ctrl_1__await');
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
    p('fixture.dart:318:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:322:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:326:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:330:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:334:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:338:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:344:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:353:14 ctrl_1__then');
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
    p('fixture.dart:366:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:370:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:374:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:378:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:382:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:386:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:392:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:401:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:406:68 func-lit');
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
    p('fixture.dart:423:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:427:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:431:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:435:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:439:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:443:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:449:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen_async();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:458:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:463:68 func-lit');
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
    p('fixture.dart:480:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:484:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:488:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:492:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:496:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:500:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:506:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__awaitfor();
    final r = o(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__await': flow_implicit_call_arg_result__await, 'flow_implicit_call_arg_result__then': flow_implicit_call_arg_result__then, 'flow_implicit_call_arg_result__listen': flow_implicit_call_arg_result__listen, 'flow_implicit_call_arg_result__listen_async': flow_implicit_call_arg_result__listen_async, 'flow_implicit_call_arg_result__awaitfor': flow_implicit_call_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
