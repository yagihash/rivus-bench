import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_section_field__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_section_field__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_section_field__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_section_field__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_section_field__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_section_field__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_section_field__await.call');
    return a;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__await()
    ..f = a
    ..v = b;
  final Fxflow_section_field__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__await() async {
  p('fixture.dart:58:14 flow_section_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_section_field__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__then? next;
  int get v {
    p('fixture.dart:69:11 Fxflow_section_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:73:7 Fxflow_section_field__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:77:8 Fxflow_section_field__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:81:7 Fxflow_section_field__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:85:7 Fxflow_section_field__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:89:7 Fxflow_section_field__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__then()
    ..f = a
    ..v = b;
  final Fxflow_section_field__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__then() async {
  p('fixture.dart:111:14 flow_section_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_section_field__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__listen? next;
  int get v {
    p('fixture.dart:123:11 Fxflow_section_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:127:7 Fxflow_section_field__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:131:8 Fxflow_section_field__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:135:7 Fxflow_section_field__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:139:7 Fxflow_section_field__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:143:7 Fxflow_section_field__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:149:14 ctxListenE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__listen()
    ..f = a
    ..v = b;
  final Fxflow_section_field__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__listen() async {
  p('fixture.dart:165:14 flow_section_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:170:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_section_field__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__listen_async? next;
  int get v {
    p('fixture.dart:186:11 Fxflow_section_field__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:190:7 Fxflow_section_field__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:194:8 Fxflow_section_field__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:198:7 Fxflow_section_field__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:202:7 Fxflow_section_field__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:206:7 Fxflow_section_field__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:212:14 ctxListenAE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__listen_async()
    ..f = a
    ..v = b;
  final Fxflow_section_field__listen_async? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__listen_async() async {
  p('fixture.dart:228:14 flow_section_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:233:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_section_field__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__awaitfor? next;
  int get v {
    p('fixture.dart:249:11 Fxflow_section_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:253:7 Fxflow_section_field__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:257:8 Fxflow_section_field__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:261:7 Fxflow_section_field__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:265:7 Fxflow_section_field__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:269:7 Fxflow_section_field__awaitfor.call');
    return a;
  }
}

Future<void> flow_section_field__awaitfor() async {
  p('fixture.dart:275:14 flow_section_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_section_field__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxflow_null_aware_cond__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__await? next;
  int get v {
    p('fixture.dart:300:11 Fxflow_null_aware_cond__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:304:7 Fxflow_null_aware_cond__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:308:8 Fxflow_null_aware_cond__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:312:7 Fxflow_null_aware_cond__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:316:7 Fxflow_null_aware_cond__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:320:7 Fxflow_null_aware_cond__await.call');
    return a;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:326:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__await()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:342:14 flow_null_aware_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fxflow_null_aware_cond__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__then? next;
  int get v {
    p('fixture.dart:353:11 Fxflow_null_aware_cond__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:357:7 Fxflow_null_aware_cond__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:361:8 Fxflow_null_aware_cond__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:365:7 Fxflow_null_aware_cond__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:369:7 Fxflow_null_aware_cond__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:373:7 Fxflow_null_aware_cond__then.call');
    return a;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:379:14 ctxThenI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__then()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:395:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fxflow_null_aware_cond__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__listen? next;
  int get v {
    p('fixture.dart:407:11 Fxflow_null_aware_cond__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:411:7 Fxflow_null_aware_cond__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:415:8 Fxflow_null_aware_cond__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:419:7 Fxflow_null_aware_cond__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:423:7 Fxflow_null_aware_cond__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:427:7 Fxflow_null_aware_cond__listen.call');
    return a;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:433:14 ctxListenI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__listen()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:449:14 flow_null_aware_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:454:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_cond__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__listen_async? next;
  int get v {
    p('fixture.dart:470:11 Fxflow_null_aware_cond__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:474:7 Fxflow_null_aware_cond__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:478:8 Fxflow_null_aware_cond__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:482:7 Fxflow_null_aware_cond__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:486:7 Fxflow_null_aware_cond__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:490:7 Fxflow_null_aware_cond__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:496:14 ctxListenAI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__listen_async()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__listen_async? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:512:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:517:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_cond__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__awaitfor? next;
  int get v {
    p('fixture.dart:533:11 Fxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:537:7 Fxflow_null_aware_cond__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:541:8 Fxflow_null_aware_cond__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:545:7 Fxflow_null_aware_cond__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:549:7 Fxflow_null_aware_cond__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:553:7 Fxflow_null_aware_cond__awaitfor.call');
    return a;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:559:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:584:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:588:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:592:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:596:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:600:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:604:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:610:14 ctxAwaitC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__await()
    ..f = a
    ..v = b;
  final Fxctrl_1__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:626:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:637:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:641:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:645:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:649:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:653:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:657:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:663:14 ctxThenC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__then()
    ..f = a
    ..v = b;
  final Fxctrl_1__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:679:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fxctrl_1__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__listen? next;
  int get v {
    p('fixture.dart:691:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:695:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:699:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:703:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:707:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:711:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:717:14 ctxListenC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__listen()
    ..f = a
    ..v = b;
  final Fxctrl_1__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:733:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:738:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_1__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__listen_async? next;
  int get v {
    p('fixture.dart:754:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:758:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:762:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:766:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:770:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:774:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:780:14 ctxListenAC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__listen_async()
    ..f = a
    ..v = b;
  final Fxctrl_1__listen_async? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:796:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:801:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__awaitfor? next;
  int get v {
    p('fixture.dart:817:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:821:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:825:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:829:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:833:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:837:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:843:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__awaitfor()
      ..f = a
      ..v = b;
    final Fxctrl_1__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxflow_section_field_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__await? next;
  String get v {
    p('fixture.dart:868:14 Fxflow_section_field_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:872:7 Fxflow_section_field_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:876:8 Fxflow_section_field_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:880:10 Fxflow_section_field_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:884:10 Fxflow_section_field_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:888:10 Fxflow_section_field_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:894:14 ctxAwaitSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__await()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__await() async {
  p('fixture.dart:910:14 flow_section_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_section_field_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__then? next;
  String get v {
    p('fixture.dart:921:14 Fxflow_section_field_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:925:7 Fxflow_section_field_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:929:8 Fxflow_section_field_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:933:10 Fxflow_section_field_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:937:10 Fxflow_section_field_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:941:10 Fxflow_section_field_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:947:14 ctxThenSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__then()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__then() async {
  p('fixture.dart:963:14 flow_section_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_section_field_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__listen? next;
  String get v {
    p('fixture.dart:975:14 Fxflow_section_field_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:979:7 Fxflow_section_field_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:983:8 Fxflow_section_field_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:987:10 Fxflow_section_field_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:991:10 Fxflow_section_field_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:995:10 Fxflow_section_field_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:1001:14 ctxListenSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__listen()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__listen() async {
  p('fixture.dart:1017:14 flow_section_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1022:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_section_field_string__listen_async {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__listen_async? next;
  String get v {
    p('fixture.dart:1038:14 Fxflow_section_field_string__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1042:7 Fxflow_section_field_string__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1046:8 Fxflow_section_field_string__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1050:10 Fxflow_section_field_string__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1054:10 Fxflow_section_field_string__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1058:10 Fxflow_section_field_string__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:1064:14 ctxListenASE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__listen_async()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__listen_async? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__listen_async() async {
  p('fixture.dart:1080:14 flow_section_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1085:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_section_field_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__awaitfor? next;
  String get v {
    p('fixture.dart:1101:14 Fxflow_section_field_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1105:7 Fxflow_section_field_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1109:8 Fxflow_section_field_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1113:10 Fxflow_section_field_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1117:10 Fxflow_section_field_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1121:10 Fxflow_section_field_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_section_field_string__awaitfor() async {
  p('fixture.dart:1127:14 flow_section_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:1152:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1156:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1160:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1164:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1168:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1172:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:1178:14 ctxAwaitSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__await()
    ..f = a
    ..v = b;
  final Fxctrl_2__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:1194:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:1205:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1209:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1213:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1217:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1221:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1225:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:1231:14 ctxThenSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__then()
    ..f = a
    ..v = b;
  final Fxctrl_2__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:1247:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fxctrl_2__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__listen? next;
  String get v {
    p('fixture.dart:1259:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1263:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1267:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1271:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1275:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1279:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:1285:14 ctxListenSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__listen()
    ..f = a
    ..v = b;
  final Fxctrl_2__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:1301:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1306:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_2__listen_async {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__listen_async? next;
  String get v {
    p('fixture.dart:1322:14 Fxctrl_2__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1326:7 Fxctrl_2__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1330:8 Fxctrl_2__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1334:10 Fxctrl_2__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1338:10 Fxctrl_2__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1342:10 Fxctrl_2__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:1348:14 ctxListenASC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__listen_async()
    ..f = a
    ..v = b;
  final Fxctrl_2__listen_async? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:1364:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1369:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_2__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__awaitfor? next;
  String get v {
    p('fixture.dart:1385:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1389:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1393:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1397:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1401:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1405:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:1411:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__awaitfor()
      ..f = a
      ..v = b;
    final Fxctrl_2__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__await': flow_section_field__await, 'flow_section_field__then': flow_section_field__then, 'flow_section_field__listen': flow_section_field__listen, 'flow_section_field__listen_async': flow_section_field__listen_async, 'flow_section_field__awaitfor': flow_section_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_section_field_string__await': flow_section_field_string__await, 'flow_section_field_string__then': flow_section_field_string__then, 'flow_section_field_string__listen': flow_section_field_string__listen, 'flow_section_field_string__listen_async': flow_section_field_string__listen_async, 'flow_section_field_string__awaitfor': flow_section_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
