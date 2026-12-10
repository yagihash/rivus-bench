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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxAwaitE');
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
  return r;
}

Future<void> flow_section_field__await() async {
  p('fixture.dart:58:14 flow_section_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_section_field__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__then? next;
  int get v {
    p('fixture.dart:70:11 Fxflow_section_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:74:7 Fxflow_section_field__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:78:8 Fxflow_section_field__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:82:7 Fxflow_section_field__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:86:7 Fxflow_section_field__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:90:7 Fxflow_section_field__then.call');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:96:13 ctxThenE');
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
  return r;
}

Future<void> flow_section_field__then() async {
  p('fixture.dart:112:14 flow_section_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_section_field__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__listen? next;
  int get v {
    p('fixture.dart:125:11 Fxflow_section_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:129:7 Fxflow_section_field__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:133:8 Fxflow_section_field__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:137:7 Fxflow_section_field__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:141:7 Fxflow_section_field__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:145:7 Fxflow_section_field__listen.call');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:151:13 ctxListenE');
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
  return r;
}

Future<void> flow_section_field__listen() async {
  p('fixture.dart:167:14 flow_section_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:172:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_section_field__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__listen_async? next;
  int get v {
    p('fixture.dart:189:11 Fxflow_section_field__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:193:7 Fxflow_section_field__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:197:8 Fxflow_section_field__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:201:7 Fxflow_section_field__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:205:7 Fxflow_section_field__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:209:7 Fxflow_section_field__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenAE');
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
  return r;
}

Future<void> flow_section_field__listen_async() async {
  p('fixture.dart:231:14 flow_section_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:236:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_section_field__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__awaitfor? next;
  int get v {
    p('fixture.dart:253:11 Fxflow_section_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:257:7 Fxflow_section_field__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:261:8 Fxflow_section_field__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:265:7 Fxflow_section_field__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:269:7 Fxflow_section_field__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:273:7 Fxflow_section_field__awaitfor.call');
    return a;
  }
}

Future<void> flow_section_field__awaitfor() async {
  p('fixture.dart:279:14 flow_section_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = r;
  }
  sink(ctxGot);
}

class Fxflow_null_aware_cond__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__await? next;
  int get v {
    p('fixture.dart:306:11 Fxflow_null_aware_cond__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:310:7 Fxflow_null_aware_cond__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:314:8 Fxflow_null_aware_cond__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:318:7 Fxflow_null_aware_cond__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:322:7 Fxflow_null_aware_cond__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:326:7 Fxflow_null_aware_cond__await.call');
    return a;
  }
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:332:13 ctxAwaitI');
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
  return r;
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:348:14 flow_null_aware_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__then? next;
  int get v {
    p('fixture.dart:360:11 Fxflow_null_aware_cond__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:364:7 Fxflow_null_aware_cond__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:368:8 Fxflow_null_aware_cond__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:372:7 Fxflow_null_aware_cond__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:376:7 Fxflow_null_aware_cond__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:380:7 Fxflow_null_aware_cond__then.call');
    return a;
  }
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:386:13 ctxThenI');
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
  return r;
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:402:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Fxflow_null_aware_cond__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__listen? next;
  int get v {
    p('fixture.dart:415:11 Fxflow_null_aware_cond__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:419:7 Fxflow_null_aware_cond__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:423:8 Fxflow_null_aware_cond__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:427:7 Fxflow_null_aware_cond__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:431:7 Fxflow_null_aware_cond__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:435:7 Fxflow_null_aware_cond__listen.call');
    return a;
  }
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:441:13 ctxListenI');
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
  return r;
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:457:14 flow_null_aware_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:462:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_null_aware_cond__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__listen_async? next;
  int get v {
    p('fixture.dart:479:11 Fxflow_null_aware_cond__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:483:7 Fxflow_null_aware_cond__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:487:8 Fxflow_null_aware_cond__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:491:7 Fxflow_null_aware_cond__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:495:7 Fxflow_null_aware_cond__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:499:7 Fxflow_null_aware_cond__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:505:13 ctxListenAI');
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
  return r;
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:521:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:526:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_null_aware_cond__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__awaitfor? next;
  int get v {
    p('fixture.dart:543:11 Fxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:547:7 Fxflow_null_aware_cond__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:551:8 Fxflow_null_aware_cond__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:555:7 Fxflow_null_aware_cond__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:559:7 Fxflow_null_aware_cond__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:563:7 Fxflow_null_aware_cond__awaitfor.call');
    return a;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:569:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    p('fixture.dart:596:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:600:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:604:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:608:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:612:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:616:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:622:13 ctxAwaitC');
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
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:638:14 ctrl_1__await');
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
    p('fixture.dart:650:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:654:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:658:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:662:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:666:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:670:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:676:13 ctxThenC');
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
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:692:14 ctrl_1__then');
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
    p('fixture.dart:705:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:709:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:713:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:717:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:721:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:725:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:731:13 ctxListenC');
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
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:747:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:752:68 func-lit');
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
    p('fixture.dart:769:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:773:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:777:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:781:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:785:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:789:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:795:13 ctxListenAC');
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
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:811:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:816:68 func-lit');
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
    p('fixture.dart:833:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:837:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:841:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:845:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:849:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:853:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:859:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__await': flow_section_field__await, 'flow_section_field__then': flow_section_field__then, 'flow_section_field__listen': flow_section_field__listen, 'flow_section_field__listen_async': flow_section_field__listen_async, 'flow_section_field__awaitfor': flow_section_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
