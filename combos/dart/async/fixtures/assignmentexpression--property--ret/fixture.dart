import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_field_store__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_field_store__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_field_store__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_field_store__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_field_store__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_field_store__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_field_store__await.call');
    return a;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__await();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> flow_field_store__await() async {
  p('fixture.dart:52:14 flow_field_store__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_field_store__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__then? next;
  int get v {
    p('fixture.dart:64:11 Fxflow_field_store__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_field_store__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_field_store__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_field_store__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_field_store__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_field_store__then.call');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:90:13 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__then();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> flow_field_store__then() async {
  p('fixture.dart:100:14 flow_field_store__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_field_store__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__listen? next;
  int get v {
    p('fixture.dart:113:11 Fxflow_field_store__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:117:7 Fxflow_field_store__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:121:8 Fxflow_field_store__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:125:7 Fxflow_field_store__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:129:7 Fxflow_field_store__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:133:7 Fxflow_field_store__listen.call');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:139:13 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__listen();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> flow_field_store__listen() async {
  p('fixture.dart:149:14 flow_field_store__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:154:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_field_store__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__listen_async? next;
  int get v {
    p('fixture.dart:171:11 Fxflow_field_store__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:175:7 Fxflow_field_store__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:179:8 Fxflow_field_store__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:183:7 Fxflow_field_store__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:187:7 Fxflow_field_store__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:191:7 Fxflow_field_store__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:197:13 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_field_store__listen_async();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> flow_field_store__listen_async() async {
  p('fixture.dart:207:14 flow_field_store__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:212:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_field_store__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_field_store__awaitfor? next;
  int get v {
    p('fixture.dart:229:11 Fxflow_field_store__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:233:7 Fxflow_field_store__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:237:8 Fxflow_field_store__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:241:7 Fxflow_field_store__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:245:7 Fxflow_field_store__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:249:7 Fxflow_field_store__awaitfor.call');
    return a;
  }
}

Future<void> flow_field_store__awaitfor() async {
  p('fixture.dart:255:14 flow_field_store__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_field_store__awaitfor();
    o.f = a;
    final r = o.f;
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
    p('fixture.dart:276:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:280:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:284:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:288:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:292:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:296:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:302:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:312:14 ctrl_1__await');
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
    p('fixture.dart:324:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:328:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:332:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:336:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:340:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:344:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:350:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:360:14 ctrl_1__then');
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
    p('fixture.dart:373:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:377:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:381:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:385:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:389:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:393:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:399:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:409:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:414:68 func-lit');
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
    p('fixture.dart:431:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:435:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:439:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:443:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:447:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:451:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:457:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen_async();
  o.f = a;
  final r = o.f;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:467:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:472:68 func-lit');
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
    p('fixture.dart:489:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:493:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:497:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:501:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:505:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:509:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:515:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__awaitfor();
    o.f = a;
    final r = o.f;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_store__await': flow_field_store__await, 'flow_field_store__then': flow_field_store__then, 'flow_field_store__listen': flow_field_store__listen, 'flow_field_store__listen_async': flow_field_store__listen_async, 'flow_field_store__awaitfor': flow_field_store__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
