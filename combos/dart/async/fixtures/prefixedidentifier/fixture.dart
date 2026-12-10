import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__await {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:15:11 Fxflow_prefixed_field__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_prefixed_field__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:23:18 Fxflow_prefixed_field__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:27:14 Fxflow_prefixed_field__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxAwaitE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__await();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__await.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__await() async {
  p('fixture.dart:49:14 flow_prefixed_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_prefixed_field__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:59:11 Fxflow_prefixed_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:63:7 Fxflow_prefixed_field__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:67:18 Fxflow_prefixed_field__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:71:14 Fxflow_prefixed_field__then.s');
    _s = x;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:77:14 ctxThenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__then();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__then.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__then() async {
  p('fixture.dart:93:14 flow_prefixed_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_prefixed_field__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:104:11 Fxflow_prefixed_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:108:7 Fxflow_prefixed_field__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:112:18 Fxflow_prefixed_field__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:116:14 Fxflow_prefixed_field__listen.s');
    _s = x;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:122:14 ctxListenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__listen();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__listen.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__listen() async {
  p('fixture.dart:138:14 flow_prefixed_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:143:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_prefixed_field__listen_async {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:158:11 Fxflow_prefixed_field__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Fxflow_prefixed_field__listen_async.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:166:18 Fxflow_prefixed_field__listen_async.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:170:14 Fxflow_prefixed_field__listen_async.s');
    _s = x;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:176:14 ctxListenAE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__listen_async();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__listen_async.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__listen_async.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__listen_async() async {
  p('fixture.dart:192:14 flow_prefixed_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:197:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_prefixed_field__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:212:11 Fxflow_prefixed_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:216:7 Fxflow_prefixed_field__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:220:18 Fxflow_prefixed_field__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:224:14 Fxflow_prefixed_field__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field__awaitfor() async {
  p('fixture.dart:230:14 flow_prefixed_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__awaitfor();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__awaitfor.s;
    sink(x + y + z);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:254:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:258:7 Fxctrl_1__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:262:18 Fxctrl_1__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:266:14 Fxctrl_1__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:272:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__await();
  o.f = a;
  o.v = b;
  Fxctrl_1__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__await.s;
  sink(x + y + z);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:288:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:298:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:302:7 Fxctrl_1__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:306:18 Fxctrl_1__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:310:14 Fxctrl_1__then.s');
    _s = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:316:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__then();
  o.f = a;
  o.v = b;
  Fxctrl_1__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__then.s;
  sink(x + y + z);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:332:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fxctrl_1__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:351:18 Fxctrl_1__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:355:14 Fxctrl_1__listen.s');
    _s = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:361:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__listen();
  o.f = a;
  o.v = b;
  Fxctrl_1__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__listen.s;
  sink(x + y + z);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:377:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:382:68 func-lit');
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
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:397:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:401:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:405:18 Fxctrl_1__listen_async.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:409:14 Fxctrl_1__listen_async.s');
    _s = x;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:415:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__listen_async();
  o.f = a;
  o.v = b;
  Fxctrl_1__listen_async.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__listen_async.s;
  sink(x + y + z);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:431:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:436:68 func-lit');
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
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:451:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:455:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:459:18 Fxctrl_1__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:463:14 Fxctrl_1__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:469:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__awaitfor();
    o.f = a;
    o.v = b;
    Fxctrl_1__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__awaitfor.s;
    sink(x + y + z);
  }
}

class Fxflow_prefixed_field_string__await {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:493:14 Fxflow_prefixed_field_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:497:7 Fxflow_prefixed_field_string__await.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:501:21 Fxflow_prefixed_field_string__await.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:505:14 Fxflow_prefixed_field_string__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:511:14 ctxAwaitSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__await();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__await.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__await() async {
  p('fixture.dart:527:14 flow_prefixed_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_prefixed_field_string__then {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:537:14 Fxflow_prefixed_field_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:541:7 Fxflow_prefixed_field_string__then.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:545:21 Fxflow_prefixed_field_string__then.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:549:14 Fxflow_prefixed_field_string__then.s');
    _s = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:555:14 ctxThenSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__then();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__then.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__then() async {
  p('fixture.dart:571:14 flow_prefixed_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_prefixed_field_string__listen {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:582:14 Fxflow_prefixed_field_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:586:7 Fxflow_prefixed_field_string__listen.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:590:21 Fxflow_prefixed_field_string__listen.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:594:14 Fxflow_prefixed_field_string__listen.s');
    _s = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:600:14 ctxListenSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__listen();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__listen.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__listen() async {
  p('fixture.dart:616:14 flow_prefixed_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:621:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_prefixed_field_string__listen_async {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:636:14 Fxflow_prefixed_field_string__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:640:7 Fxflow_prefixed_field_string__listen_async.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:644:21 Fxflow_prefixed_field_string__listen_async.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:648:14 Fxflow_prefixed_field_string__listen_async.s');
    _s = x;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:654:14 ctxListenASE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__listen_async();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__listen_async.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__listen_async.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__listen_async() async {
  p('fixture.dart:670:14 flow_prefixed_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:675:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_prefixed_field_string__awaitfor {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:690:14 Fxflow_prefixed_field_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:694:7 Fxflow_prefixed_field_string__awaitfor.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:698:21 Fxflow_prefixed_field_string__awaitfor.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:702:14 Fxflow_prefixed_field_string__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field_string__awaitfor() async {
  p('fixture.dart:708:14 flow_prefixed_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final c = "c30";
    final o = Fxflow_prefixed_field_string__awaitfor();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field_string__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field_string__awaitfor.s;
    sinkString(x + y + z);
  }
}

class Fxctrl_2__await {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:732:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:736:7 Fxctrl_2__await.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:740:21 Fxctrl_2__await.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:744:14 Fxctrl_2__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:750:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__await();
  o.f = a;
  o.v = b;
  Fxctrl_2__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__await.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:766:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:776:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:780:7 Fxctrl_2__then.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:784:21 Fxctrl_2__then.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:788:14 Fxctrl_2__then.s');
    _s = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:794:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__then();
  o.f = a;
  o.v = b;
  Fxctrl_2__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__then.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:810:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fxctrl_2__listen {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:821:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:825:7 Fxctrl_2__listen.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:829:21 Fxctrl_2__listen.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:833:14 Fxctrl_2__listen.s');
    _s = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:839:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__listen();
  o.f = a;
  o.v = b;
  Fxctrl_2__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__listen.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:855:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:860:74 func-lit');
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
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:875:14 Fxctrl_2__listen_async.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:879:7 Fxctrl_2__listen_async.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:883:21 Fxctrl_2__listen_async.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:887:14 Fxctrl_2__listen_async.s');
    _s = x;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:893:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__listen_async();
  o.f = a;
  o.v = b;
  Fxctrl_2__listen_async.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__listen_async.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:909:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:914:74 func-lit');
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
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:929:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:933:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:937:21 Fxctrl_2__awaitfor.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:941:14 Fxctrl_2__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:947:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final c = "c30";
    final o = Fxctrl_2__awaitfor();
    o.f = a;
    o.v = b;
    Fxctrl_2__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_2__awaitfor.s;
    sinkString(x + y + z);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__await': flow_prefixed_field__await, 'flow_prefixed_field__then': flow_prefixed_field__then, 'flow_prefixed_field__listen': flow_prefixed_field__listen, 'flow_prefixed_field__listen_async': flow_prefixed_field__listen_async, 'flow_prefixed_field__awaitfor': flow_prefixed_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_prefixed_field_string__await': flow_prefixed_field_string__await, 'flow_prefixed_field_string__then': flow_prefixed_field_string__then, 'flow_prefixed_field_string__listen': flow_prefixed_field_string__listen, 'flow_prefixed_field_string__listen_async': flow_prefixed_field_string__listen_async, 'flow_prefixed_field_string__awaitfor': flow_prefixed_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
