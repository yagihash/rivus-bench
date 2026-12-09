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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__await();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> flow_set_get__await() async {
  p('fixture.dart:33:14 flow_set_get__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__then {
  int _v = 0;
  int get v {
    p('fixture.dart:42:11 Bxflow_set_get__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:46:7 Bxflow_set_get__then.v');
    _v = x;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__then();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> flow_set_get__then() async {
  p('fixture.dart:62:14 flow_set_get__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bxflow_set_get__listen {
  int _v = 0;
  int get v {
    p('fixture.dart:72:11 Bxflow_set_get__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Bxflow_set_get__listen.v');
    _v = x;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:82:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__listen();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> flow_set_get__listen() async {
  p('fixture.dart:92:14 flow_set_get__listen');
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

class Bxflow_set_get__awaitfor {
  int _v = 0;
  int get v {
    p('fixture.dart:111:11 Bxflow_set_get__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:115:7 Bxflow_set_get__awaitfor.v');
    _v = x;
  }
}

Future<void> flow_set_get__awaitfor() async {
  p('fixture.dart:121:14 flow_set_get__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__awaitfor();
    b.v = a;
    final r = b.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bxctrl_1__await {
  int _v = 0;
  int get v {
    p('fixture.dart:139:11 Bxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:143:7 Bxctrl_1__await.v');
    _v = x;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:149:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__await();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:159:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__then {
  int _v = 0;
  int get v {
    p('fixture.dart:168:11 Bxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:172:7 Bxctrl_1__then.v');
    _v = x;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:178:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__then();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:188:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bxctrl_1__listen {
  int _v = 0;
  int get v {
    p('fixture.dart:198:11 Bxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:202:7 Bxctrl_1__listen.v');
    _v = x;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:208:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__listen();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:218:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:223:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bxctrl_1__awaitfor {
  int _v = 0;
  int get v {
    p('fixture.dart:237:11 Bxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:241:7 Bxctrl_1__awaitfor.v');
    _v = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:247:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__awaitfor();
    b.v = a;
    final r = b.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__await': flow_set_get__await, 'flow_set_get__then': flow_set_get__then, 'flow_set_get__listen': flow_set_get__listen, 'flow_set_get__awaitfor': flow_set_get__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
