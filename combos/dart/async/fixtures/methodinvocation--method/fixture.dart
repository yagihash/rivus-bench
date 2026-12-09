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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_method_arg__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__awaitfor? next;
  int get v {
    p('fixture.dart:166:11 Fxflow_method_arg__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:170:7 Fxflow_method_arg__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:174:8 Fxflow_method_arg__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:178:7 Fxflow_method_arg__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:182:7 Fxflow_method_arg__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:186:7 Fxflow_method_arg__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg__awaitfor() async {
  p('fixture.dart:192:14 flow_method_arg__awaitfor');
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
    p('fixture.dart:212:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:216:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:220:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:224:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:228:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:232:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:238:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__await();
  o.f = b;
  final r = o.addf(a);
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
  final b = 20;
  final o = Fxctrl_1__then();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:297:14 ctrl_1__then');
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
    p('fixture.dart:309:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:313:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:317:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:321:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:325:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:329:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:335:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__listen();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:346:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__awaitfor? next;
  int get v {
    p('fixture.dart:362:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:366:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:370:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:374:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:378:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:382:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:388:14 ctrl_1__awaitfor');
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
    p('fixture.dart:408:14 Fxflow_method_arg_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:412:7 Fxflow_method_arg_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:416:8 Fxflow_method_arg_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:420:10 Fxflow_method_arg_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:424:10 Fxflow_method_arg_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:428:10 Fxflow_method_arg_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:434:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__await() async {
  p('fixture.dart:445:14 flow_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_method_arg_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__then? next;
  String get v {
    p('fixture.dart:456:14 Fxflow_method_arg_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:460:7 Fxflow_method_arg_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:464:8 Fxflow_method_arg_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:468:10 Fxflow_method_arg_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:472:10 Fxflow_method_arg_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:476:10 Fxflow_method_arg_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:482:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__then() async {
  p('fixture.dart:493:14 flow_method_arg_string__then');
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
    p('fixture.dart:505:14 Fxflow_method_arg_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:509:7 Fxflow_method_arg_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:513:8 Fxflow_method_arg_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:517:10 Fxflow_method_arg_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:521:10 Fxflow_method_arg_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:525:10 Fxflow_method_arg_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:531:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__listen() async {
  p('fixture.dart:542:14 flow_method_arg_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_method_arg_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__awaitfor? next;
  String get v {
    p('fixture.dart:558:14 Fxflow_method_arg_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:562:7 Fxflow_method_arg_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:566:8 Fxflow_method_arg_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:570:10 Fxflow_method_arg_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:574:10 Fxflow_method_arg_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:578:10 Fxflow_method_arg_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_method_arg_string__awaitfor() async {
  p('fixture.dart:584:14 flow_method_arg_string__awaitfor');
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
    p('fixture.dart:604:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:608:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:612:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:616:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:620:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:624:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:630:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__await();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:641:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:652:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:656:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:660:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:664:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:668:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:672:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:678:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__then();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:689:14 ctrl_2__then');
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
    p('fixture.dart:701:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:705:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:709:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:713:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:717:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:721:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:727:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__listen();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:738:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxctrl_2__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__awaitfor? next;
  String get v {
    p('fixture.dart:754:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:758:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:762:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:766:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:770:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:774:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:780:14 ctrl_2__awaitfor');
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
