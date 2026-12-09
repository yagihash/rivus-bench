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

class Fxflow_setter_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__awaitfor? next;
  int get v {
    p('fixture.dart:174:11 Fxflow_setter_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:178:7 Fxflow_setter_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:182:8 Fxflow_setter_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:186:7 Fxflow_setter_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:190:7 Fxflow_setter_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:194:7 Fxflow_setter_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_setter_arg__awaitfor() async {
  p('fixture.dart:200:14 flow_setter_arg__awaitfor');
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
    p('fixture.dart:221:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:225:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:229:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:233:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:237:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:241:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:247:14 ctxAwaitC');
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
  p('fixture.dart:259:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:270:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:274:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:278:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:282:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:286:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:290:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:296:14 ctxThenC');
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
  p('fixture.dart:308:14 ctrl_1__then');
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
    p('fixture.dart:320:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:324:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:328:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:332:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:336:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:340:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:346:14 ctxListenC');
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
  p('fixture.dart:358:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:363:68 func-lit');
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
    p('fixture.dart:379:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:383:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:387:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:391:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:395:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:399:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:405:14 ctrl_1__awaitfor');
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
    p('fixture.dart:426:14 Fxflow_setter_arg_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:430:7 Fxflow_setter_arg_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:434:8 Fxflow_setter_arg_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:438:10 Fxflow_setter_arg_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:442:10 Fxflow_setter_arg_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:446:10 Fxflow_setter_arg_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:452:14 ctxAwaitSE');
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
  p('fixture.dart:464:14 flow_setter_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_setter_arg_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__then? next;
  String get v {
    p('fixture.dart:475:14 Fxflow_setter_arg_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:479:7 Fxflow_setter_arg_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:483:8 Fxflow_setter_arg_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:487:10 Fxflow_setter_arg_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:491:10 Fxflow_setter_arg_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:495:10 Fxflow_setter_arg_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:501:14 ctxThenSE');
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
  p('fixture.dart:513:14 flow_setter_arg_string__then');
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
    p('fixture.dart:525:14 Fxflow_setter_arg_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:529:7 Fxflow_setter_arg_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:533:8 Fxflow_setter_arg_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:537:10 Fxflow_setter_arg_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:541:10 Fxflow_setter_arg_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:545:10 Fxflow_setter_arg_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:551:14 ctxListenSE');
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
  p('fixture.dart:563:14 flow_setter_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:568:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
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
    p('fixture.dart:584:14 Fxflow_setter_arg_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:588:7 Fxflow_setter_arg_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:592:8 Fxflow_setter_arg_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:596:10 Fxflow_setter_arg_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:600:10 Fxflow_setter_arg_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:604:10 Fxflow_setter_arg_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_setter_arg_string__awaitfor() async {
  p('fixture.dart:610:14 flow_setter_arg_string__awaitfor');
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
    p('fixture.dart:631:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:635:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:639:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:643:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:647:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:651:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:657:14 ctxAwaitSC');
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
  p('fixture.dart:669:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:680:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:684:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:688:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:692:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:696:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:700:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:706:14 ctxThenSC');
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
  p('fixture.dart:718:14 ctrl_2__then');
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
    p('fixture.dart:730:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:734:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:738:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:742:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:746:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:750:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:756:14 ctxListenSC');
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
  p('fixture.dart:768:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:773:74 func-lit');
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
    p('fixture.dart:789:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:793:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:797:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:801:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:805:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:809:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:815:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__await': flow_setter_arg__await, 'flow_setter_arg__then': flow_setter_arg__then, 'flow_setter_arg__listen': flow_setter_arg__listen, 'flow_setter_arg__awaitfor': flow_setter_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_setter_arg_string__await': flow_setter_arg_string__await, 'flow_setter_arg_string__then': flow_setter_arg_string__then, 'flow_setter_arg_string__listen': flow_setter_arg_string__listen, 'flow_setter_arg_string__awaitfor': flow_setter_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
