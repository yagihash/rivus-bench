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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__await();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__await() async {
  p('fixture.dart:33:14 flow_store_load__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:42:16 Ixflow_store_load__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:46:17 Ixflow_store_load__then.[]=');
    _v = x;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__then();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__then() async {
  p('fixture.dart:62:14 flow_store_load__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Ixflow_store_load__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:72:16 Ixflow_store_load__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:76:17 Ixflow_store_load__listen.[]=');
    _v = x;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:82:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__listen();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__listen() async {
  p('fixture.dart:92:14 flow_store_load__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ixflow_store_load__listen_async {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:111:16 Ixflow_store_load__listen_async.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:115:17 Ixflow_store_load__listen_async.[]=');
    _v = x;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:121:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__listen_async();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__listen_async() async {
  p('fixture.dart:131:14 flow_store_load__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:136:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ixflow_store_load__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:150:16 Ixflow_store_load__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:154:17 Ixflow_store_load__awaitfor.[]=');
    _v = x;
  }
}

Future<void> flow_store_load__awaitfor() async {
  p('fixture.dart:160:14 flow_store_load__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__awaitfor();
    b[0] = a;
    final r = b[1];
    ctxGot = r;
  }
  sink(ctxGot);
}

class Ixctrl_1__await {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:178:16 Ixctrl_1__await.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:182:17 Ixctrl_1__await.[]=');
    _v = x;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:188:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__await();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Ixctrl_1__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:207:16 Ixctrl_1__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:211:17 Ixctrl_1__then.[]=');
    _v = x;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:217:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__then();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Ixctrl_1__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:237:16 Ixctrl_1__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:241:17 Ixctrl_1__listen.[]=');
    _v = x;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:247:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__listen();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ixctrl_1__listen_async {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:276:16 Ixctrl_1__listen_async.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:280:17 Ixctrl_1__listen_async.[]=');
    _v = x;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:286:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__listen_async();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ixctrl_1__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:315:16 Ixctrl_1__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:319:17 Ixctrl_1__awaitfor.[]=');
    _v = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:325:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__awaitfor();
    b[0] = a;
    final r = b[1];
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__await': flow_store_load__await, 'flow_store_load__then': flow_store_load__then, 'flow_store_load__listen': flow_store_load__listen, 'flow_store_load__listen_async': flow_store_load__listen_async, 'flow_store_load__awaitfor': flow_store_load__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
