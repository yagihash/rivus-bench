import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_call_through_ref__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_call_through_ref__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_call_through_ref__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_call_through_ref__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_call_through_ref__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_call_through_ref__await.call');
    return a;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__await();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> flow_call_through_ref__await() async {
  p('fixture.dart:52:14 flow_call_through_ref__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_call_through_ref__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__then? next;
  int get v {
    p('fixture.dart:63:11 Fxflow_call_through_ref__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:67:7 Fxflow_call_through_ref__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:71:8 Fxflow_call_through_ref__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:75:7 Fxflow_call_through_ref__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:79:7 Fxflow_call_through_ref__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:83:7 Fxflow_call_through_ref__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:89:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__then();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> flow_call_through_ref__then() async {
  p('fixture.dart:99:14 flow_call_through_ref__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_call_through_ref__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__listen? next;
  int get v {
    p('fixture.dart:111:11 Fxflow_call_through_ref__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:115:7 Fxflow_call_through_ref__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:119:8 Fxflow_call_through_ref__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:123:7 Fxflow_call_through_ref__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:127:7 Fxflow_call_through_ref__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:131:7 Fxflow_call_through_ref__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:137:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__listen();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> flow_call_through_ref__listen() async {
  p('fixture.dart:147:14 flow_call_through_ref__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:152:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_call_through_ref__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__awaitfor? next;
  int get v {
    p('fixture.dart:168:11 Fxflow_call_through_ref__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:172:7 Fxflow_call_through_ref__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:176:8 Fxflow_call_through_ref__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:180:7 Fxflow_call_through_ref__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:184:7 Fxflow_call_through_ref__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:188:7 Fxflow_call_through_ref__awaitfor.call');
    return a;
  }
}

Future<void> flow_call_through_ref__awaitfor() async {
  p('fixture.dart:194:14 flow_call_through_ref__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__awaitfor();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:213:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:217:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:221:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:225:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:229:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:233:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:249:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:260:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:264:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:268:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:272:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:276:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:280:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:286:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:296:14 ctrl_1__then');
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
    p('fixture.dart:308:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:312:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:316:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:320:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:324:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:328:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:334:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:344:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:349:68 func-lit');
    ctxPending = ctxListenC(ctxV);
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
    p('fixture.dart:365:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:369:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:373:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:377:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:381:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:385:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:391:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__awaitfor();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

class Fxflow_call_through_ref_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__await? next;
  String get v {
    p('fixture.dart:410:14 Fxflow_call_through_ref_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:414:7 Fxflow_call_through_ref_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:418:8 Fxflow_call_through_ref_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:422:10 Fxflow_call_through_ref_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:426:10 Fxflow_call_through_ref_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:430:10 Fxflow_call_through_ref_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:436:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__await();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__await() async {
  p('fixture.dart:446:14 flow_call_through_ref_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_call_through_ref_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__then? next;
  String get v {
    p('fixture.dart:457:14 Fxflow_call_through_ref_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:461:7 Fxflow_call_through_ref_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:465:8 Fxflow_call_through_ref_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:469:10 Fxflow_call_through_ref_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:473:10 Fxflow_call_through_ref_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:477:10 Fxflow_call_through_ref_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:483:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__then();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__then() async {
  p('fixture.dart:493:14 flow_call_through_ref_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_call_through_ref_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__listen? next;
  String get v {
    p('fixture.dart:505:14 Fxflow_call_through_ref_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:509:7 Fxflow_call_through_ref_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:513:8 Fxflow_call_through_ref_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:517:10 Fxflow_call_through_ref_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:521:10 Fxflow_call_through_ref_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:525:10 Fxflow_call_through_ref_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:531:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__listen();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__listen() async {
  p('fixture.dart:541:14 flow_call_through_ref_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:546:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_call_through_ref_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__awaitfor? next;
  String get v {
    p('fixture.dart:562:14 Fxflow_call_through_ref_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:566:7 Fxflow_call_through_ref_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:570:8 Fxflow_call_through_ref_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:574:10 Fxflow_call_through_ref_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:578:10 Fxflow_call_through_ref_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:582:10 Fxflow_call_through_ref_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_call_through_ref_string__awaitfor() async {
  p('fixture.dart:588:14 flow_call_through_ref_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_call_through_ref_string__awaitfor();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:607:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:611:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:615:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:619:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:623:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:627:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:633:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__await();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:643:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:654:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:658:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:662:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:666:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:670:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:674:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:680:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__then();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:690:14 ctrl_2__then');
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
    p('fixture.dart:702:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:706:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:710:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:714:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:718:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:722:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:728:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__listen();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:738:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:743:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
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
    p('fixture.dart:759:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:763:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:767:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:771:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:775:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:779:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:785:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__awaitfor();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__await': flow_call_through_ref__await, 'flow_call_through_ref__then': flow_call_through_ref__then, 'flow_call_through_ref__listen': flow_call_through_ref__listen, 'flow_call_through_ref__awaitfor': flow_call_through_ref__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_call_through_ref_string__await': flow_call_through_ref_string__await, 'flow_call_through_ref_string__then': flow_call_through_ref_string__then, 'flow_call_through_ref_string__listen': flow_call_through_ref_string__listen, 'flow_call_through_ref_string__awaitfor': flow_call_through_ref_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
