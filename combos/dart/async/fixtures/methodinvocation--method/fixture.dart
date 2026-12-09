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

class Fxflow_method_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__awaitfor? next;
  int get v {
    p('fixture.dart:171:11 Fxflow_method_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:175:7 Fxflow_method_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:179:8 Fxflow_method_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:183:7 Fxflow_method_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:187:7 Fxflow_method_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:191:7 Fxflow_method_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg__awaitfor() async {
  p('fixture.dart:197:14 flow_method_arg__awaitfor');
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
    p('fixture.dart:217:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:221:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:225:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:229:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:233:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:237:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:243:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:254:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:265:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:269:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:273:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:277:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:281:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:285:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:291:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__then();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:302:14 ctrl_1__then');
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
    p('fixture.dart:314:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:318:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:322:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:326:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:330:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:334:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:340:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:351:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:356:68 func-lit');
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
    p('fixture.dart:372:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:376:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:380:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:384:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:388:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:392:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:398:14 ctrl_1__awaitfor');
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
    p('fixture.dart:418:14 Fxflow_method_arg_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:422:7 Fxflow_method_arg_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:426:8 Fxflow_method_arg_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:430:10 Fxflow_method_arg_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:434:10 Fxflow_method_arg_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:438:10 Fxflow_method_arg_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:444:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__await() async {
  p('fixture.dart:455:14 flow_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_method_arg_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__then? next;
  String get v {
    p('fixture.dart:466:14 Fxflow_method_arg_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:470:7 Fxflow_method_arg_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:474:8 Fxflow_method_arg_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:478:10 Fxflow_method_arg_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:482:10 Fxflow_method_arg_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:486:10 Fxflow_method_arg_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:492:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__then() async {
  p('fixture.dart:503:14 flow_method_arg_string__then');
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
    p('fixture.dart:515:14 Fxflow_method_arg_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:519:7 Fxflow_method_arg_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:523:8 Fxflow_method_arg_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:527:10 Fxflow_method_arg_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:531:10 Fxflow_method_arg_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:535:10 Fxflow_method_arg_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:541:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__listen() async {
  p('fixture.dart:552:14 flow_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:557:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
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
    p('fixture.dart:573:14 Fxflow_method_arg_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:577:7 Fxflow_method_arg_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:581:8 Fxflow_method_arg_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:585:10 Fxflow_method_arg_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:589:10 Fxflow_method_arg_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:593:10 Fxflow_method_arg_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg_string__awaitfor() async {
  p('fixture.dart:599:14 flow_method_arg_string__awaitfor');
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
    p('fixture.dart:619:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:623:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:627:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:631:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:635:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:639:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:645:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:656:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:667:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:671:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:675:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:679:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:683:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:687:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:693:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:704:14 ctrl_2__then');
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
    p('fixture.dart:716:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:720:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:724:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:728:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:732:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:736:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:742:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:753:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:758:74 func-lit');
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
    p('fixture.dart:774:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:778:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:782:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:786:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:790:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:794:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:800:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__await': flow_method_arg__await, 'flow_method_arg__then': flow_method_arg__then, 'flow_method_arg__listen': flow_method_arg__listen, 'flow_method_arg__awaitfor': flow_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_method_arg_string__await': flow_method_arg_string__await, 'flow_method_arg_string__then': flow_method_arg_string__then, 'flow_method_arg_string__listen': flow_method_arg_string__listen, 'flow_method_arg_string__awaitfor': flow_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
