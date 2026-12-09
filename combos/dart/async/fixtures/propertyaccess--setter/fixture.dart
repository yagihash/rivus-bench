import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get__await {
  int _v = 0;
  int get v {
    p('fixture.dart:13:11 Bxflow_set_get__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:17:7 Bxflow_set_get__await.v');
    _v = x;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__await();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> flow_set_get__await() async {
  p('fixture.dart:33:14 flow_set_get__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bxflow_set_get__then {
  int _v = 0;
  int get v {
    p('fixture.dart:41:11 Bxflow_set_get__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:45:7 Bxflow_set_get__then.v');
    _v = x;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__then();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> flow_set_get__then() async {
  p('fixture.dart:61:14 flow_set_get__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bxflow_set_get__listen {
  int _v = 0;
  int get v {
    p('fixture.dart:70:11 Bxflow_set_get__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:74:7 Bxflow_set_get__listen.v');
    _v = x;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__listen();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> flow_set_get__listen() async {
  p('fixture.dart:90:14 flow_set_get__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:95:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_set_get__awaitfor {
  int _v = 0;
  int get v {
    p('fixture.dart:108:11 Bxflow_set_get__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:112:7 Bxflow_set_get__awaitfor.v');
    _v = x;
  }
}

Future<void> flow_set_get__awaitfor() async {
  p('fixture.dart:118:14 flow_set_get__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__awaitfor();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

class Bxctrl_1__await {
  int _v = 0;
  int get v {
    p('fixture.dart:134:11 Bxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:138:7 Bxctrl_1__await.v');
    _v = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:144:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__await();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:154:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bxctrl_1__then {
  int _v = 0;
  int get v {
    p('fixture.dart:162:11 Bxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:166:7 Bxctrl_1__then.v');
    _v = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:172:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__then();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:182:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bxctrl_1__listen {
  int _v = 0;
  int get v {
    p('fixture.dart:191:11 Bxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:195:7 Bxctrl_1__listen.v');
    _v = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:201:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__listen();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:211:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:216:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxctrl_1__awaitfor {
  int _v = 0;
  int get v {
    p('fixture.dart:229:11 Bxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:233:7 Bxctrl_1__awaitfor.v');
    _v = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:239:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__awaitfor();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

class Bxflow_set_get_string__await {
  String _v = "";
  String get v {
    p('fixture.dart:255:14 Bxflow_set_get_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:259:7 Bxflow_set_get_string__await.v');
    _v = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:265:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__await();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_set_get_string__await() async {
  p('fixture.dart:275:14 flow_set_get_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bxflow_set_get_string__then {
  String _v = "";
  String get v {
    p('fixture.dart:283:14 Bxflow_set_get_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:287:7 Bxflow_set_get_string__then.v');
    _v = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:293:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__then();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_set_get_string__then() async {
  p('fixture.dart:303:14 flow_set_get_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bxflow_set_get_string__listen {
  String _v = "";
  String get v {
    p('fixture.dart:312:14 Bxflow_set_get_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:316:7 Bxflow_set_get_string__listen.v');
    _v = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:322:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__listen();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_set_get_string__listen() async {
  p('fixture.dart:332:14 flow_set_get_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:337:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_set_get_string__awaitfor {
  String _v = "";
  String get v {
    p('fixture.dart:350:14 Bxflow_set_get_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:354:7 Bxflow_set_get_string__awaitfor.v');
    _v = x;
  }
}

Future<void> flow_set_get_string__awaitfor() async {
  p('fixture.dart:360:14 flow_set_get_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_set_get_string__awaitfor();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

class Bxctrl_2__await {
  String _v = "";
  String get v {
    p('fixture.dart:376:14 Bxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:380:7 Bxctrl_2__await.v');
    _v = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:386:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__await();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:396:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bxctrl_2__then {
  String _v = "";
  String get v {
    p('fixture.dart:404:14 Bxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:408:7 Bxctrl_2__then.v');
    _v = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:414:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__then();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:424:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bxctrl_2__listen {
  String _v = "";
  String get v {
    p('fixture.dart:433:14 Bxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:437:7 Bxctrl_2__listen.v');
    _v = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:443:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__listen();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:453:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:458:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxctrl_2__awaitfor {
  String _v = "";
  String get v {
    p('fixture.dart:471:14 Bxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:475:7 Bxctrl_2__awaitfor.v');
    _v = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:481:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__awaitfor();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__await': flow_set_get__await, 'flow_set_get__then': flow_set_get__then, 'flow_set_get__listen': flow_set_get__listen, 'flow_set_get__awaitfor': flow_set_get__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_set_get_string__await': flow_set_get_string__await, 'flow_set_get_string__then': flow_set_get_string__then, 'flow_set_get_string__listen': flow_set_get_string__listen, 'flow_set_get_string__awaitfor': flow_set_get_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
