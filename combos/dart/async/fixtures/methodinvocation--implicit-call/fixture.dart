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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__await();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__await() async {
  p('fixture.dart:51:14 flow_implicit_call_arg_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_implicit_call_arg_result__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__then? next;
  int get v {
    p('fixture.dart:62:11 Fxflow_implicit_call_arg_result__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:66:7 Fxflow_implicit_call_arg_result__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:70:8 Fxflow_implicit_call_arg_result__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:74:7 Fxflow_implicit_call_arg_result__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:78:7 Fxflow_implicit_call_arg_result__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:82:7 Fxflow_implicit_call_arg_result__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:88:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__then();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__then() async {
  p('fixture.dart:97:14 flow_implicit_call_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_implicit_call_arg_result__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__listen? next;
  int get v {
    p('fixture.dart:109:11 Fxflow_implicit_call_arg_result__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:113:7 Fxflow_implicit_call_arg_result__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:117:8 Fxflow_implicit_call_arg_result__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:121:7 Fxflow_implicit_call_arg_result__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:125:7 Fxflow_implicit_call_arg_result__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:129:7 Fxflow_implicit_call_arg_result__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:135:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__listen();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__listen() async {
  p('fixture.dart:144:14 flow_implicit_call_arg_result__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:149:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_implicit_call_arg_result__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__listen_async? next;
  int get v {
    p('fixture.dart:165:11 Fxflow_implicit_call_arg_result__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:169:7 Fxflow_implicit_call_arg_result__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:173:8 Fxflow_implicit_call_arg_result__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:177:7 Fxflow_implicit_call_arg_result__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:181:7 Fxflow_implicit_call_arg_result__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:185:7 Fxflow_implicit_call_arg_result__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:191:14 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__listen_async();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__listen_async() async {
  p('fixture.dart:200:14 flow_implicit_call_arg_result__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:205:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_implicit_call_arg_result__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__awaitfor? next;
  int get v {
    p('fixture.dart:221:11 Fxflow_implicit_call_arg_result__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:225:7 Fxflow_implicit_call_arg_result__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:229:8 Fxflow_implicit_call_arg_result__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:233:7 Fxflow_implicit_call_arg_result__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:237:7 Fxflow_implicit_call_arg_result__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:241:7 Fxflow_implicit_call_arg_result__awaitfor.call');
    return a;
  }
}

Future<void> flow_implicit_call_arg_result__awaitfor() async {
  p('fixture.dart:247:14 flow_implicit_call_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__awaitfor();
    final r = o(a);
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:265:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:269:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:273:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:277:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:281:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:285:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:291:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:300:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:311:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:315:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:319:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:323:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:327:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:331:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:337:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:346:14 ctrl_1__then');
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
    p('fixture.dart:358:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:362:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:366:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:370:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:374:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:378:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:384:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:393:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:398:68 func-lit');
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
    p('fixture.dart:414:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:418:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:422:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:426:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:430:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:434:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:440:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen_async();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:449:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:454:68 func-lit');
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
    p('fixture.dart:470:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:474:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:478:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:482:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:486:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:490:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:496:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__awaitfor();
    final r = o(a);
    sink(r);
  }
}

class Fxflow_implicit_call_arg_result_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__await? next;
  String get v {
    p('fixture.dart:514:14 Fxflow_implicit_call_arg_result_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:518:7 Fxflow_implicit_call_arg_result_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:522:8 Fxflow_implicit_call_arg_result_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:526:10 Fxflow_implicit_call_arg_result_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:530:10 Fxflow_implicit_call_arg_result_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:534:10 Fxflow_implicit_call_arg_result_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:540:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__await();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__await() async {
  p('fixture.dart:549:14 flow_implicit_call_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_implicit_call_arg_result_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__then? next;
  String get v {
    p('fixture.dart:560:14 Fxflow_implicit_call_arg_result_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:564:7 Fxflow_implicit_call_arg_result_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:568:8 Fxflow_implicit_call_arg_result_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:572:10 Fxflow_implicit_call_arg_result_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:576:10 Fxflow_implicit_call_arg_result_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:580:10 Fxflow_implicit_call_arg_result_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:586:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__then();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__then() async {
  p('fixture.dart:595:14 flow_implicit_call_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_implicit_call_arg_result_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__listen? next;
  String get v {
    p('fixture.dart:607:14 Fxflow_implicit_call_arg_result_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:611:7 Fxflow_implicit_call_arg_result_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:615:8 Fxflow_implicit_call_arg_result_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:619:10 Fxflow_implicit_call_arg_result_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:623:10 Fxflow_implicit_call_arg_result_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:627:10 Fxflow_implicit_call_arg_result_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:633:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__listen();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__listen() async {
  p('fixture.dart:642:14 flow_implicit_call_arg_result_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:647:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_implicit_call_arg_result_string__listen_async {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__listen_async? next;
  String get v {
    p('fixture.dart:663:14 Fxflow_implicit_call_arg_result_string__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:667:7 Fxflow_implicit_call_arg_result_string__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:671:8 Fxflow_implicit_call_arg_result_string__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:675:10 Fxflow_implicit_call_arg_result_string__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:679:10 Fxflow_implicit_call_arg_result_string__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:683:10 Fxflow_implicit_call_arg_result_string__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:689:14 ctxListenASE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__listen_async();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__listen_async() async {
  p('fixture.dart:698:14 flow_implicit_call_arg_result_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:703:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_implicit_call_arg_result_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__awaitfor? next;
  String get v {
    p('fixture.dart:719:14 Fxflow_implicit_call_arg_result_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:723:7 Fxflow_implicit_call_arg_result_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:727:8 Fxflow_implicit_call_arg_result_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:731:10 Fxflow_implicit_call_arg_result_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:735:10 Fxflow_implicit_call_arg_result_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:739:10 Fxflow_implicit_call_arg_result_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_implicit_call_arg_result_string__awaitfor() async {
  p('fixture.dart:745:14 flow_implicit_call_arg_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result_string__awaitfor();
    final r = o(a);
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:763:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:767:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:771:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:775:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:779:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:783:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:789:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__await();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:798:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:809:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:813:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:817:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:821:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:825:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:829:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:835:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__then();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:844:14 ctrl_2__then');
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
    p('fixture.dart:856:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:860:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:864:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:868:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:872:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:876:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:882:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__listen();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:891:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:896:74 func-lit');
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
    p('fixture.dart:912:14 Fxctrl_2__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:916:7 Fxctrl_2__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:920:8 Fxctrl_2__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:924:10 Fxctrl_2__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:928:10 Fxctrl_2__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:932:10 Fxctrl_2__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:938:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__listen_async();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:947:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:952:74 func-lit');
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
    p('fixture.dart:968:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:972:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:976:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:980:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:984:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:988:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:994:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__awaitfor();
    final r = o(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__await': flow_implicit_call_arg_result__await, 'flow_implicit_call_arg_result__then': flow_implicit_call_arg_result__then, 'flow_implicit_call_arg_result__listen': flow_implicit_call_arg_result__listen, 'flow_implicit_call_arg_result__listen_async': flow_implicit_call_arg_result__listen_async, 'flow_implicit_call_arg_result__awaitfor': flow_implicit_call_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_implicit_call_arg_result_string__await': flow_implicit_call_arg_result_string__await, 'flow_implicit_call_arg_result_string__then': flow_implicit_call_arg_result_string__then, 'flow_implicit_call_arg_result_string__listen': flow_implicit_call_arg_result_string__listen, 'flow_implicit_call_arg_result_string__listen_async': flow_implicit_call_arg_result_string__listen_async, 'flow_implicit_call_arg_result_string__awaitfor': flow_implicit_call_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
