import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__await {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:13:16 Ixflow_store_load__await.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:17:17 Ixflow_store_load__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__await();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__await() async {
  p('fixture.dart:33:14 flow_store_load__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Ixflow_store_load__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:41:16 Ixflow_store_load__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:45:17 Ixflow_store_load__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__then();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__then() async {
  p('fixture.dart:61:14 flow_store_load__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Ixflow_store_load__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:70:16 Ixflow_store_load__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:74:17 Ixflow_store_load__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__listen();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__listen() async {
  p('fixture.dart:90:14 flow_store_load__listen');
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

class Ixflow_store_load__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:108:16 Ixflow_store_load__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:112:17 Ixflow_store_load__awaitfor.[]=');
    _v = x;
  }
}

Future<void> flow_store_load__awaitfor() async {
  p('fixture.dart:118:14 flow_store_load__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__awaitfor();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class Ixctrl_1__await {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:134:16 Ixctrl_1__await.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:138:17 Ixctrl_1__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:144:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__await();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:154:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Ixctrl_1__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:162:16 Ixctrl_1__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:166:17 Ixctrl_1__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:172:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__then();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:182:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Ixctrl_1__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:191:16 Ixctrl_1__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:195:17 Ixctrl_1__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:201:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__listen();
  b[0] = a;
  final r = b[1];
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

class Ixctrl_1__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:229:16 Ixctrl_1__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:233:17 Ixctrl_1__awaitfor.[]=');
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
    final b = Ixctrl_1__awaitfor();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class Ixflow_store_load_string__await {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:255:19 Ixflow_store_load_string__await.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:259:17 Ixflow_store_load_string__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:265:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__await();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__await() async {
  p('fixture.dart:275:14 flow_store_load_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Ixflow_store_load_string__then {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:283:19 Ixflow_store_load_string__then.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:287:17 Ixflow_store_load_string__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:293:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__then();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__then() async {
  p('fixture.dart:303:14 flow_store_load_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Ixflow_store_load_string__listen {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:312:19 Ixflow_store_load_string__listen.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:316:17 Ixflow_store_load_string__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:322:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__listen();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__listen() async {
  p('fixture.dart:332:14 flow_store_load_string__listen');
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

class Ixflow_store_load_string__awaitfor {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:350:19 Ixflow_store_load_string__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:354:17 Ixflow_store_load_string__awaitfor.[]=');
    _v = x;
  }
}

Future<void> flow_store_load_string__awaitfor() async {
  p('fixture.dart:360:14 flow_store_load_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__awaitfor();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

class Ixctrl_2__await {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:376:19 Ixctrl_2__await.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:380:17 Ixctrl_2__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:386:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__await();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:396:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Ixctrl_2__then {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:404:19 Ixctrl_2__then.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:408:17 Ixctrl_2__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:414:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__then();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:424:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Ixctrl_2__listen {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:433:19 Ixctrl_2__listen.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:437:17 Ixctrl_2__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:443:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__listen();
  b[0] = a;
  final r = b[1];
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

class Ixctrl_2__awaitfor {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:471:19 Ixctrl_2__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:475:17 Ixctrl_2__awaitfor.[]=');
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
    final b = Ixctrl_2__awaitfor();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__await': flow_store_load__await, 'flow_store_load__then': flow_store_load__then, 'flow_store_load__listen': flow_store_load__listen, 'flow_store_load__awaitfor': flow_store_load__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_store_load_string__await': flow_store_load_string__await, 'flow_store_load_string__then': flow_store_load_string__then, 'flow_store_load_string__listen': flow_store_load_string__listen, 'flow_store_load_string__awaitfor': flow_store_load_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
