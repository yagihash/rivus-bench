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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__await();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__await() async {
  p('fixture.dart:53:14 flow_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_method_arg__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__then? next;
  int get v {
    p('fixture.dart:64:11 Fxflow_method_arg__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_method_arg__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_method_arg__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_method_arg__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_method_arg__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_method_arg__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:90:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__then();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__then() async {
  p('fixture.dart:101:14 flow_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_method_arg__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__listen? next;
  int get v {
    p('fixture.dart:113:11 Fxflow_method_arg__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:117:7 Fxflow_method_arg__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:121:8 Fxflow_method_arg__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:125:7 Fxflow_method_arg__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:129:7 Fxflow_method_arg__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:133:7 Fxflow_method_arg__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:139:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__listen();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__listen() async {
  p('fixture.dart:150:14 flow_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:155:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_method_arg__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__listen_async? next;
  int get v {
    p('fixture.dart:171:11 Fxflow_method_arg__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:175:7 Fxflow_method_arg__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:179:8 Fxflow_method_arg__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:183:7 Fxflow_method_arg__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:187:7 Fxflow_method_arg__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:191:7 Fxflow_method_arg__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:197:14 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__listen_async();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__listen_async() async {
  p('fixture.dart:208:14 flow_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:213:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_method_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__awaitfor? next;
  int get v {
    p('fixture.dart:229:11 Fxflow_method_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:233:7 Fxflow_method_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:237:8 Fxflow_method_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:241:7 Fxflow_method_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:245:7 Fxflow_method_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:249:7 Fxflow_method_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg__awaitfor() async {
  p('fixture.dart:255:14 flow_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__awaitfor();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:275:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:279:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:283:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:287:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:291:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:295:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:301:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:312:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:323:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:327:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:331:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:335:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:339:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:343:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:349:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__then();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:360:14 ctrl_1__then');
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
    p('fixture.dart:372:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:376:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:380:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:384:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:388:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:392:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:398:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:409:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:414:68 func-lit');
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
    p('fixture.dart:430:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:434:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:438:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:442:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:446:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:450:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:456:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen_async();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:467:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:472:68 func-lit');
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
    p('fixture.dart:488:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:492:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:496:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:500:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:504:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:508:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:514:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__awaitfor();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class Fxflow_method_arg_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__await? next;
  String get v {
    p('fixture.dart:534:14 Fxflow_method_arg_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:538:7 Fxflow_method_arg_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:542:8 Fxflow_method_arg_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:546:10 Fxflow_method_arg_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:550:10 Fxflow_method_arg_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:554:10 Fxflow_method_arg_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:560:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__await() async {
  p('fixture.dart:571:14 flow_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_method_arg_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__then? next;
  String get v {
    p('fixture.dart:582:14 Fxflow_method_arg_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:586:7 Fxflow_method_arg_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:590:8 Fxflow_method_arg_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:594:10 Fxflow_method_arg_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:598:10 Fxflow_method_arg_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:602:10 Fxflow_method_arg_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:608:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__then() async {
  p('fixture.dart:619:14 flow_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_method_arg_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__listen? next;
  String get v {
    p('fixture.dart:631:14 Fxflow_method_arg_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:635:7 Fxflow_method_arg_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:639:8 Fxflow_method_arg_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:643:10 Fxflow_method_arg_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:647:10 Fxflow_method_arg_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:651:10 Fxflow_method_arg_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:657:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__listen() async {
  p('fixture.dart:668:14 flow_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:673:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_method_arg_string__listen_async {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__listen_async? next;
  String get v {
    p('fixture.dart:689:14 Fxflow_method_arg_string__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:693:7 Fxflow_method_arg_string__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:697:8 Fxflow_method_arg_string__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:701:10 Fxflow_method_arg_string__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:705:10 Fxflow_method_arg_string__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:709:10 Fxflow_method_arg_string__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:715:14 ctxListenASE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__listen_async();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__listen_async() async {
  p('fixture.dart:726:14 flow_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:731:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_method_arg_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__awaitfor? next;
  String get v {
    p('fixture.dart:747:14 Fxflow_method_arg_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:751:7 Fxflow_method_arg_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:755:8 Fxflow_method_arg_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:759:10 Fxflow_method_arg_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:763:10 Fxflow_method_arg_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:767:10 Fxflow_method_arg_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg_string__awaitfor() async {
  p('fixture.dart:773:14 flow_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__awaitfor();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:793:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:797:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:801:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:805:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:809:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:813:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:819:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:830:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:841:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:845:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:849:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:853:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:857:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:861:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:867:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:878:14 ctrl_2__then');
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
    p('fixture.dart:890:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:894:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:898:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:902:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:906:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:910:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:916:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:927:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:932:74 func-lit');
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
    p('fixture.dart:948:14 Fxctrl_2__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:952:7 Fxctrl_2__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:956:8 Fxctrl_2__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:960:10 Fxctrl_2__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:964:10 Fxctrl_2__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:968:10 Fxctrl_2__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:974:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen_async();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:985:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:990:74 func-lit');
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
    p('fixture.dart:1006:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1010:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1014:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1018:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1022:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1026:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:1032:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__awaitfor();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__await': flow_method_arg__await, 'flow_method_arg__then': flow_method_arg__then, 'flow_method_arg__listen': flow_method_arg__listen, 'flow_method_arg__listen_async': flow_method_arg__listen_async, 'flow_method_arg__awaitfor': flow_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_method_arg_string__await': flow_method_arg_string__await, 'flow_method_arg_string__then': flow_method_arg_string__then, 'flow_method_arg_string__listen': flow_method_arg_string__listen, 'flow_method_arg_string__listen_async': flow_method_arg_string__listen_async, 'flow_method_arg_string__awaitfor': flow_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
