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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:33:13 ctxAwaitE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__await() async {
  p('fixture.dart:49:14 flow_prefixed_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:60:11 Fxflow_prefixed_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:64:7 Fxflow_prefixed_field__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:68:18 Fxflow_prefixed_field__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:72:14 Fxflow_prefixed_field__then.s');
    _s = x;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:78:13 ctxThenE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__then() async {
  p('fixture.dart:94:14 flow_prefixed_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_prefixed_field__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:106:11 Fxflow_prefixed_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:110:7 Fxflow_prefixed_field__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:114:18 Fxflow_prefixed_field__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:118:14 Fxflow_prefixed_field__listen.s');
    _s = x;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:124:13 ctxListenE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__listen() async {
  p('fixture.dart:140:14 flow_prefixed_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:145:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_prefixed_field__listen_async {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:161:11 Fxflow_prefixed_field__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:165:7 Fxflow_prefixed_field__listen_async.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:169:18 Fxflow_prefixed_field__listen_async.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:173:14 Fxflow_prefixed_field__listen_async.s');
    _s = x;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:179:13 ctxListenAE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__listen_async() async {
  p('fixture.dart:195:14 flow_prefixed_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:200:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_prefixed_field__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:216:11 Fxflow_prefixed_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:220:7 Fxflow_prefixed_field__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:224:18 Fxflow_prefixed_field__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:228:14 Fxflow_prefixed_field__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field__awaitfor() async {
  p('fixture.dart:234:14 flow_prefixed_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x + y + z;
  }
  sink(ctxGot);
}

class Fxctrl_1__await {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:260:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:264:7 Fxctrl_1__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:268:18 Fxctrl_1__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:272:14 Fxctrl_1__await.s');
    _s = x;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:278:13 ctxAwaitC');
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
  return x + y + z;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:294:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:305:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:309:7 Fxctrl_1__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:313:18 Fxctrl_1__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:317:14 Fxctrl_1__then.s');
    _s = x;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:323:13 ctxThenC');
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
  return x + y + z;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:339:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fxctrl_1__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:351:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:355:7 Fxctrl_1__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:359:18 Fxctrl_1__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:363:14 Fxctrl_1__listen.s');
    _s = x;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:369:13 ctxListenC');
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
  return x + y + z;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:385:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:390:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__listen_async {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:406:11 Fxctrl_1__listen_async.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:410:7 Fxctrl_1__listen_async.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:414:18 Fxctrl_1__listen_async.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:418:14 Fxctrl_1__listen_async.s');
    _s = x;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:424:13 ctxListenAC');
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
  return x + y + z;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:440:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:445:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:461:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:465:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:469:18 Fxctrl_1__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:473:14 Fxctrl_1__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:479:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x + y + z;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__await': flow_prefixed_field__await, 'flow_prefixed_field__then': flow_prefixed_field__then, 'flow_prefixed_field__listen': flow_prefixed_field__listen, 'flow_prefixed_field__listen_async': flow_prefixed_field__listen_async, 'flow_prefixed_field__awaitfor': flow_prefixed_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
