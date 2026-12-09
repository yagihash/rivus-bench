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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_implicit_call_arg_result__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__awaitfor? next;
  int get v {
    p('fixture.dart:160:11 Fxflow_implicit_call_arg_result__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:164:7 Fxflow_implicit_call_arg_result__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:168:8 Fxflow_implicit_call_arg_result__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:172:7 Fxflow_implicit_call_arg_result__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:176:7 Fxflow_implicit_call_arg_result__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:180:7 Fxflow_implicit_call_arg_result__awaitfor.call');
    return a;
  }
}

Future<void> flow_implicit_call_arg_result__awaitfor() async {
  p('fixture.dart:186:14 flow_implicit_call_arg_result__awaitfor');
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
    p('fixture.dart:204:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:208:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:212:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:216:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:220:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:224:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:239:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:250:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:254:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:258:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:262:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:266:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:270:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:276:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:285:14 ctrl_1__then');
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
    p('fixture.dart:297:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:301:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:305:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:309:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:313:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:317:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:323:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:332:14 ctrl_1__listen');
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
    p('fixture.dart:348:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:352:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:356:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:360:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:364:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:368:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:374:14 ctrl_1__awaitfor');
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
    p('fixture.dart:392:14 Fxflow_implicit_call_arg_result_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:396:7 Fxflow_implicit_call_arg_result_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:400:8 Fxflow_implicit_call_arg_result_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:404:10 Fxflow_implicit_call_arg_result_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:408:10 Fxflow_implicit_call_arg_result_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:412:10 Fxflow_implicit_call_arg_result_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:418:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__await();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__await() async {
  p('fixture.dart:427:14 flow_implicit_call_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_implicit_call_arg_result_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__then? next;
  String get v {
    p('fixture.dart:438:14 Fxflow_implicit_call_arg_result_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:442:7 Fxflow_implicit_call_arg_result_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:446:8 Fxflow_implicit_call_arg_result_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:450:10 Fxflow_implicit_call_arg_result_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:454:10 Fxflow_implicit_call_arg_result_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:458:10 Fxflow_implicit_call_arg_result_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:464:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__then();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__then() async {
  p('fixture.dart:473:14 flow_implicit_call_arg_result_string__then');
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
    p('fixture.dart:485:14 Fxflow_implicit_call_arg_result_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:489:7 Fxflow_implicit_call_arg_result_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:493:8 Fxflow_implicit_call_arg_result_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:497:10 Fxflow_implicit_call_arg_result_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:501:10 Fxflow_implicit_call_arg_result_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:505:10 Fxflow_implicit_call_arg_result_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:511:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__listen();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__listen() async {
  p('fixture.dart:520:14 flow_implicit_call_arg_result_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_implicit_call_arg_result_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__awaitfor? next;
  String get v {
    p('fixture.dart:536:14 Fxflow_implicit_call_arg_result_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:540:7 Fxflow_implicit_call_arg_result_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:544:8 Fxflow_implicit_call_arg_result_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:548:10 Fxflow_implicit_call_arg_result_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:552:10 Fxflow_implicit_call_arg_result_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:556:10 Fxflow_implicit_call_arg_result_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_implicit_call_arg_result_string__awaitfor() async {
  p('fixture.dart:562:14 flow_implicit_call_arg_result_string__awaitfor');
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
    p('fixture.dart:580:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:584:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:588:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:592:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:596:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:600:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:606:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__await();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:615:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:626:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:630:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:634:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:638:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:642:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:646:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:652:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__then();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:661:14 ctrl_2__then');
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
    p('fixture.dart:673:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:677:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:681:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:685:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:689:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:693:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:699:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__listen();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:708:14 ctrl_2__listen');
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
    p('fixture.dart:724:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:728:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:732:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:736:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:740:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:744:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:750:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__await': flow_implicit_call_arg_result__await, 'flow_implicit_call_arg_result__then': flow_implicit_call_arg_result__then, 'flow_implicit_call_arg_result__listen': flow_implicit_call_arg_result__listen, 'flow_implicit_call_arg_result__awaitfor': flow_implicit_call_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_implicit_call_arg_result_string__await': flow_implicit_call_arg_result_string__await, 'flow_implicit_call_arg_result_string__then': flow_implicit_call_arg_result_string__then, 'flow_implicit_call_arg_result_string__listen': flow_implicit_call_arg_result_string__listen, 'flow_implicit_call_arg_result_string__awaitfor': flow_implicit_call_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
