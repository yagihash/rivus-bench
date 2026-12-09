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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_call_through_ref__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__awaitfor? next;
  int get v {
    p('fixture.dart:163:11 Fxflow_call_through_ref__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:167:7 Fxflow_call_through_ref__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:171:8 Fxflow_call_through_ref__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:175:7 Fxflow_call_through_ref__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:179:7 Fxflow_call_through_ref__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:183:7 Fxflow_call_through_ref__awaitfor.call');
    return a;
  }
}

Future<void> flow_call_through_ref__awaitfor() async {
  p('fixture.dart:189:14 flow_call_through_ref__awaitfor');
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
    p('fixture.dart:208:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:212:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:216:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:220:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:224:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:228:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:234:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__await();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:244:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:255:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:259:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:263:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:267:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:271:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:275:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:281:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__then();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:291:14 ctrl_1__then');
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
    p('fixture.dart:303:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:307:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:311:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:315:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:319:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:323:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:329:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__listen();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:339:14 ctrl_1__listen');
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
    p('fixture.dart:355:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:359:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:363:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:367:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:371:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:375:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:381:14 ctrl_1__awaitfor');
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
    p('fixture.dart:400:14 Fxflow_call_through_ref_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:404:7 Fxflow_call_through_ref_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:408:8 Fxflow_call_through_ref_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:412:10 Fxflow_call_through_ref_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:416:10 Fxflow_call_through_ref_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:420:10 Fxflow_call_through_ref_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:426:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__await();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__await() async {
  p('fixture.dart:436:14 flow_call_through_ref_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_call_through_ref_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__then? next;
  String get v {
    p('fixture.dart:447:14 Fxflow_call_through_ref_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:451:7 Fxflow_call_through_ref_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:455:8 Fxflow_call_through_ref_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:459:10 Fxflow_call_through_ref_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:463:10 Fxflow_call_through_ref_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:467:10 Fxflow_call_through_ref_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:473:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__then();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__then() async {
  p('fixture.dart:483:14 flow_call_through_ref_string__then');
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
    p('fixture.dart:495:14 Fxflow_call_through_ref_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:499:7 Fxflow_call_through_ref_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:503:8 Fxflow_call_through_ref_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:507:10 Fxflow_call_through_ref_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:511:10 Fxflow_call_through_ref_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:515:10 Fxflow_call_through_ref_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:521:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__listen();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__listen() async {
  p('fixture.dart:531:14 flow_call_through_ref_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_call_through_ref_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__awaitfor? next;
  String get v {
    p('fixture.dart:547:14 Fxflow_call_through_ref_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:551:7 Fxflow_call_through_ref_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:555:8 Fxflow_call_through_ref_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:559:10 Fxflow_call_through_ref_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:563:10 Fxflow_call_through_ref_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:567:10 Fxflow_call_through_ref_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_call_through_ref_string__awaitfor() async {
  p('fixture.dart:573:14 flow_call_through_ref_string__awaitfor');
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
    p('fixture.dart:592:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:596:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:600:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:604:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:608:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:612:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:618:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__await();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:628:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:639:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:643:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:647:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:651:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:655:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:659:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:665:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__then();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:675:14 ctrl_2__then');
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
    p('fixture.dart:687:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:691:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:695:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:699:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:703:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:707:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:713:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__listen();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:723:14 ctrl_2__listen');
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
    p('fixture.dart:739:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:743:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:747:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:751:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:755:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:759:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:765:14 ctrl_2__awaitfor');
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
