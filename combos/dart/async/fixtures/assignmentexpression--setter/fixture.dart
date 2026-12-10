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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__await() async {
  p('fixture.dart:54:14 flow_setter_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_setter_arg__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__then? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_setter_arg__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_setter_arg__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_setter_arg__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_setter_arg__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_setter_arg__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_setter_arg__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:91:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__then() async {
  p('fixture.dart:103:14 flow_setter_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_setter_arg__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__listen? next;
  int get v {
    p('fixture.dart:115:11 Fxflow_setter_arg__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:119:7 Fxflow_setter_arg__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:123:8 Fxflow_setter_arg__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:127:7 Fxflow_setter_arg__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:131:7 Fxflow_setter_arg__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:135:7 Fxflow_setter_arg__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:141:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__listen() async {
  p('fixture.dart:153:14 flow_setter_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:158:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_setter_arg__listen_async {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__listen_async? next;
  int get v {
    p('fixture.dart:174:11 Fxflow_setter_arg__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:178:7 Fxflow_setter_arg__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:182:8 Fxflow_setter_arg__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:186:7 Fxflow_setter_arg__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:190:7 Fxflow_setter_arg__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:194:7 Fxflow_setter_arg__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:200:14 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__listen_async() async {
  p('fixture.dart:212:14 flow_setter_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:217:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_setter_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__awaitfor? next;
  int get v {
    p('fixture.dart:233:11 Fxflow_setter_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:237:7 Fxflow_setter_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:241:8 Fxflow_setter_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:245:7 Fxflow_setter_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:249:7 Fxflow_setter_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:253:7 Fxflow_setter_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_setter_arg__awaitfor() async {
  p('fixture.dart:259:14 flow_setter_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:280:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:284:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:288:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:292:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:296:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:300:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:306:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:318:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:329:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:333:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:337:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:341:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:345:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:349:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:355:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:367:14 ctrl_1__then');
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
    p('fixture.dart:379:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:383:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:387:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:391:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:395:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:399:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:405:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:417:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:422:68 func-lit');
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
    p('fixture.dart:438:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:442:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:446:8 Fxctrl_1__listen_async.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:450:7 Fxctrl_1__listen_async.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:454:7 Fxctrl_1__listen_async.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:458:7 Fxctrl_1__listen_async.call');
    return a;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:464:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:476:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:481:68 func-lit');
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
    p('fixture.dart:497:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:501:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:505:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:509:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:513:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:517:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:523:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

class Fxflow_setter_arg_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__await? next;
  String get v {
    p('fixture.dart:544:14 Fxflow_setter_arg_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:548:7 Fxflow_setter_arg_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:552:8 Fxflow_setter_arg_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:556:10 Fxflow_setter_arg_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:560:10 Fxflow_setter_arg_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:564:10 Fxflow_setter_arg_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:570:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__await() async {
  p('fixture.dart:582:14 flow_setter_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_setter_arg_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__then? next;
  String get v {
    p('fixture.dart:593:14 Fxflow_setter_arg_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:597:7 Fxflow_setter_arg_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:601:8 Fxflow_setter_arg_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:605:10 Fxflow_setter_arg_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:609:10 Fxflow_setter_arg_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:613:10 Fxflow_setter_arg_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:619:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__then() async {
  p('fixture.dart:631:14 flow_setter_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_setter_arg_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__listen? next;
  String get v {
    p('fixture.dart:643:14 Fxflow_setter_arg_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:647:7 Fxflow_setter_arg_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:651:8 Fxflow_setter_arg_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:655:10 Fxflow_setter_arg_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:659:10 Fxflow_setter_arg_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:663:10 Fxflow_setter_arg_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:669:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__listen() async {
  p('fixture.dart:681:14 flow_setter_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:686:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_setter_arg_string__listen_async {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__listen_async? next;
  String get v {
    p('fixture.dart:702:14 Fxflow_setter_arg_string__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:706:7 Fxflow_setter_arg_string__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:710:8 Fxflow_setter_arg_string__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:714:10 Fxflow_setter_arg_string__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:718:10 Fxflow_setter_arg_string__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:722:10 Fxflow_setter_arg_string__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:728:14 ctxListenASE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__listen_async() async {
  p('fixture.dart:740:14 flow_setter_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:745:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_setter_arg_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__awaitfor? next;
  String get v {
    p('fixture.dart:761:14 Fxflow_setter_arg_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:765:7 Fxflow_setter_arg_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:769:8 Fxflow_setter_arg_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:773:10 Fxflow_setter_arg_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:777:10 Fxflow_setter_arg_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:781:10 Fxflow_setter_arg_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_setter_arg_string__awaitfor() async {
  p('fixture.dart:787:14 flow_setter_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:808:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:812:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:816:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:820:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:824:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:828:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:834:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__await();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:846:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:857:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:861:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:865:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:869:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:873:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:877:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:883:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__then();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:895:14 ctrl_2__then');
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
    p('fixture.dart:907:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:911:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:915:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:919:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:923:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:927:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:933:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:945:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:950:74 func-lit');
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
    p('fixture.dart:966:14 Fxctrl_2__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:970:7 Fxctrl_2__listen_async.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:974:8 Fxctrl_2__listen_async.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:978:10 Fxctrl_2__listen_async.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:982:10 Fxctrl_2__listen_async.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:986:10 Fxctrl_2__listen_async.call');
    return a;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:992:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen_async();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:1004:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1009:74 func-lit');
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
    p('fixture.dart:1025:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1029:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1033:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1037:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1041:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1045:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:1051:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__awaitfor();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__await': flow_setter_arg__await, 'flow_setter_arg__then': flow_setter_arg__then, 'flow_setter_arg__listen': flow_setter_arg__listen, 'flow_setter_arg__listen_async': flow_setter_arg__listen_async, 'flow_setter_arg__awaitfor': flow_setter_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_setter_arg_string__await': flow_setter_arg_string__await, 'flow_setter_arg_string__then': flow_setter_arg_string__then, 'flow_setter_arg_string__listen': flow_setter_arg_string__listen, 'flow_setter_arg_string__listen_async': flow_setter_arg_string__listen_async, 'flow_setter_arg_string__awaitfor': flow_setter_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
