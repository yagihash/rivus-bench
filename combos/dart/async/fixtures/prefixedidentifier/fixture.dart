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

class Fxflow_prefixed_field__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:158:11 Fxflow_prefixed_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Fxflow_prefixed_field__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:166:18 Fxflow_prefixed_field__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:170:14 Fxflow_prefixed_field__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field__awaitfor() async {
  p('fixture.dart:176:14 flow_prefixed_field__awaitfor');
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
    p('fixture.dart:200:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:204:7 Fxctrl_1__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:208:18 Fxctrl_1__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:212:14 Fxctrl_1__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:218:14 ctxAwaitC');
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
  p('fixture.dart:234:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:244:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:248:7 Fxctrl_1__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:252:18 Fxctrl_1__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:256:14 Fxctrl_1__then.s');
    _s = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:262:14 ctxThenC');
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
  p('fixture.dart:278:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fxctrl_1__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:289:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:293:7 Fxctrl_1__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:297:18 Fxctrl_1__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:301:14 Fxctrl_1__listen.s');
    _s = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:307:14 ctxListenC');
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
  p('fixture.dart:323:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:328:68 func-lit');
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
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:351:18 Fxctrl_1__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:355:14 Fxctrl_1__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:361:14 ctrl_1__awaitfor');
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
    p('fixture.dart:385:14 Fxflow_prefixed_field_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:389:7 Fxflow_prefixed_field_string__await.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:393:21 Fxflow_prefixed_field_string__await.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:397:14 Fxflow_prefixed_field_string__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:403:14 ctxAwaitSE');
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
  p('fixture.dart:419:14 flow_prefixed_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_prefixed_field_string__then {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:429:14 Fxflow_prefixed_field_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:433:7 Fxflow_prefixed_field_string__then.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:437:21 Fxflow_prefixed_field_string__then.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:441:14 Fxflow_prefixed_field_string__then.s');
    _s = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:447:14 ctxThenSE');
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
  p('fixture.dart:463:14 flow_prefixed_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_prefixed_field_string__listen {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:474:14 Fxflow_prefixed_field_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:478:7 Fxflow_prefixed_field_string__listen.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:482:21 Fxflow_prefixed_field_string__listen.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:486:14 Fxflow_prefixed_field_string__listen.s');
    _s = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:492:14 ctxListenSE');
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
  p('fixture.dart:508:14 flow_prefixed_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:513:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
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
    p('fixture.dart:528:14 Fxflow_prefixed_field_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:532:7 Fxflow_prefixed_field_string__awaitfor.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:536:21 Fxflow_prefixed_field_string__awaitfor.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:540:14 Fxflow_prefixed_field_string__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field_string__awaitfor() async {
  p('fixture.dart:546:14 flow_prefixed_field_string__awaitfor');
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
    p('fixture.dart:570:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:574:7 Fxctrl_2__await.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:578:21 Fxctrl_2__await.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:582:14 Fxctrl_2__await.s');
    _s = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:588:14 ctxAwaitSC');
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
  p('fixture.dart:604:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:614:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:618:7 Fxctrl_2__then.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:622:21 Fxctrl_2__then.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:626:14 Fxctrl_2__then.s');
    _s = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:632:14 ctxThenSC');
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
  p('fixture.dart:648:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fxctrl_2__listen {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:659:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:663:7 Fxctrl_2__listen.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:667:21 Fxctrl_2__listen.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:671:14 Fxctrl_2__listen.s');
    _s = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:677:14 ctxListenSC');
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
  p('fixture.dart:693:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:698:74 func-lit');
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
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:713:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:717:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:721:21 Fxctrl_2__awaitfor.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:725:14 Fxctrl_2__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:731:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__await': flow_prefixed_field__await, 'flow_prefixed_field__then': flow_prefixed_field__then, 'flow_prefixed_field__listen': flow_prefixed_field__listen, 'flow_prefixed_field__awaitfor': flow_prefixed_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_prefixed_field_string__await': flow_prefixed_field_string__await, 'flow_prefixed_field_string__then': flow_prefixed_field_string__then, 'flow_prefixed_field_string__listen': flow_prefixed_field_string__listen, 'flow_prefixed_field_string__awaitfor': flow_prefixed_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
